(ns frontend.worker.profile-sync
  "Session-scoped synchronization, independent of graph selection."
  (:require [frontend.worker.profile-sync.client-op :as client-op]
            [frontend.worker.profile-sync.transport :as transport]
            [frontend.worker.profile-sync.migration :as migration]
            [frontend.worker.shared-service :as shared-service]
            [lambdaisland.glogi :as log]
            [promesa.core :as p]))

(defonce *running (atom nil))
(defonce *socket (atom nil))
(defonce *timer (atom nil))
(defonce *stopped? (atom false))
(defonce *error (atom nil))

(defn broadcast! [] (shared-service/broadcast-to-clients! :profile/state (assoc (client-op/status) :error @*error)))

(defn- pull!
  []
  (p/let [page (transport/request (str "pull?limit=500&cursor=" (client-op/cursor)))]
    (client-op/apply-page! page)
    (when (seq (:changes page))
      (shared-service/broadcast-to-clients! :profile/changed (:changes page)))
    (when (:more page) (pull!))))

(defn- push!
  [remaining]
  (when (pos? remaining)
    (when-let [operation (client-op/next-operation!)]
      (p/let [response (transport/request "push" {:operations [(transport/operation-payload operation)]})
              result (first (:results response))]
        (when-not (= (:id operation) (:id result))
          (throw (ex-info "Invalid profile acknowledgement" {})))
        (client-op/acknowledge! operation result)
        (push! (dec remaining))))))

(declare synchronize! wake!)

(defn- connect!
  []
  (when (and (not @*stopped?) (nil? @*socket))
    (let [url (js/URL. "/selfhost/profile-sync/events" (.-origin js/location))
          _ (set! (.-protocol url) (if (= "https:" (.-protocol url)) "wss:" "ws:"))
          socket (js/WebSocket. (str url))]
      (reset! *socket socket)
      (set! (.-onmessage socket) #(wake!))
      (set! (.-onclose socket) #(reset! *socket nil))
      (set! (.-onerror socket) #(.close socket)))))

(defn synchronize!
  []
  (or @*running
      (when-not @*stopped?
        (let [work (-> (p/do! (pull!) (push! 100) (pull!)
                              (reset! *error nil)
                              (client-op/set-meta! "initialized" "true"))
                       (p/catch (fn [error]
                                  (reset! *error (ex-message error))
                                  (log/warn :profile-sync/failed {:error error})
                                  (throw error)))
                       (p/finally #(do (reset! *running nil) (broadcast!))))]
          (reset! *running work)
          work))))

(defn wake!
  []
  (connect!)
  (-> (synchronize!) (p/catch (fn [_] nil))))

(defn start!
  [user-id]
  (p/let [_ (client-op/open! user-id)
          _ (reset! *stopped? false)
          _ (-> (synchronize!)
                (p/catch (fn [error]
                           (when-not (client-op/meta-value "initialized") (throw error)))))
          _ (migration/import!)]
    (reset! *timer (js/setInterval wake! 3000))
    (connect!)
    (broadcast!)))

(defn flush!
  []
  (p/let [_ (synchronize!)]
    (cond
      (pos? (client-op/conflicts)) (throw (ex-info "Profile conflicts are retained locally. Edit the conflicting settings before signing out." {}))
      (pos? (client-op/pending)) (flush!)
      :else true)))

(defn stop!
  []
  (reset! *stopped? true)
  (when @*timer (js/clearInterval @*timer))
  (when @*socket (.close @*socket))
  (reset! *timer nil)
  (reset! *socket nil))
