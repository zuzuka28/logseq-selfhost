(ns frontend.handler.profile
  "Main-thread profile facade using Logseq's worker RPC and native notifications."
  (:require ["comlink" :as Comlink]
            [cljs-bean.core :as bean]
            [frontend.handler.notification :as notification]
            [frontend.selfhost.resources :as resources]
            [logseq.db :as ldb]
            [promesa.core :as p]))

(defonce *worker (atom nil))
(defonce *remote (atom nil))
(defonce *status (atom {:pending 0 :conflicts 0}))
(defonce *applying-settings (atom {}))

(defn settings-echo? [id value] (= value (get @*applying-settings id ::missing)))

(defn invoke
  [operation & args]
  (p/let [result (.remoteInvoke ^js @*remote (str "thread-api/" (name operation))
                                (ldb/write-transit-str args))
          value (ldb/read-transit-str result)]
    (if (or (instance? ExceptionInfo value) (instance? js/Error value)) (throw value) value)))

(defn load! [category key] (invoke :profile-load category (resources/encode-key key)))
(defn list! [category]
  (p/let [documents (invoke :profile-list category)]
    (into {} (map (fn [[key value]] [(resources/decode-key key) value])) documents)))
(defn save! [category key value] (invoke :profile-mutate category (resources/encode-key key) value))
(defn delete! [category key] (save! category key nil))
(defn flush! [] (invoke :profile-flush))

(defn- plugin-instance [id] (try (js/LSPluginCore.ensurePlugin id) (catch :default _ nil)))

(defn- apply-settings!
  [id ^js plugin value]
  (when plugin
    (let [^js settings (.-settings plugin)
          value (or value {})
          disabled? (boolean (:disabled value))
          was-disabled? (boolean (.-disabled plugin))]
      (when-not (= (bean/->clj (.toJSON settings)) value)
        (swap! *applying-settings assoc id (merge {:disabled false} value))
        (try (.replace settings (bean/->js value))
             (finally (swap! *applying-settings dissoc id))))
      (when (not= disabled? was-disabled?)
        (js-invoke js/LSPluginCore (if disabled? "disable" "enable") id)))))

(defn- apply-installed!
  [id ^js plugin value]
  (cond
    (and plugin (nil? value)) (.unregister js/LSPluginCore id)
    (and value (nil? plugin))
    (.register js/LSPluginCore (bean/->js (resources/prepare-plugin value)))
    (and value plugin)
    (let [^js options (.-options plugin)
          source (resources/source-package (bean/->clj (.-webPkg options)))]
      (when (not= source (:webPkg value))
        (set! (.-webPkg options) (bean/->js (:webPkg (resources/prepare-plugin value))))
        (.reload plugin)))))

(defn- apply-live-change!
  [{:keys [category key]}]
  (when (and (exists? js/LSPluginCore) (.-hostMounted js/LSPluginCore))
    (let [id (resources/decode-key key)]
      (-> (p/let [value (load! category id)
                  plugin (plugin-instance id)]
            (case category
              "settings" (apply-settings! id plugin value)
              "installed" (apply-installed! id plugin value)
              "preferences" (when value
                              (p/do! (.saveUserPreferences js/LSPluginCore (bean/->js value))
                                     (.activateUserPreferences js/LSPluginCore)))
              nil))
          (p/catch #(notification/show! (str "Could not apply synchronized plugin data: " (ex-message %)) :error))))))

(defn- on-message!
  [event]
  (when (string? (.-data event))
    (let [[type data] (ldb/read-transit-str (.-data event))]
      (case type
        :profile/state (let [previous @*status]
                         (reset! *status data)
                         (when (not= (:error previous) (:error data))
                           (if (:error data)
                             (notification/show! "Plugin synchronization is unavailable. Changes are saved on this device and will retry automatically."
                                                 :warning false :profile-sync)
                             (notification/clear! :profile-sync)))
                         (if (pos? (:conflicts data))
                           (notification/show! "Plugin settings changed on another device. Both versions are retained locally; saving the affected settings resolves the conflict."
                                               :warning false :profile-conflict)
                           (notification/clear! :profile-conflict)))
        :profile/changed (doseq [change data] (apply-live-change! change))
        nil))))

(defn initialize!
  [user-id]
  (let [worker (js/Worker. "js/profile-worker.js")
        remote (Comlink/wrap worker)]
    (reset! *worker worker)
    (reset! *remote remote)
    (.addEventListener worker "message" on-message!)
    (p/do! (.initialize remote user-id)
           (p/let [status (invoke :profile-status)] (reset! *status status)))))

(defn logout!
  []
  (-> (p/do! (flush!) (.assign js/location "/selfhost/logout"))
      (p/catch (fn [error] (notification/show! (ex-message error) :error) (throw error)))))
