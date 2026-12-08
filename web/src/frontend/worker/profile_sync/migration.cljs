(ns frontend.worker.profile-sync.migration
  "One-time import of browser-only plugin metadata after server catch-up."
  (:require [cljs-bean.core :as bean]
            [clojure.string :as string]
            [frontend.common.idbkv :as idb]
            [frontend.selfhost.resources :as resources]
            [frontend.worker.profile-sync.client-op :as client-op]
            [promesa.core :as p]))

(defn- import-document!
  [category key value]
  (let [key (resources/encode-key key)]
    ;; Server tombstones are authoritative too; legacy copies cannot revive them.
    (when-not (client-op/document category key)
      (client-op/mutate! category key value))))

(defn import!
  []
  (when-not (client-op/meta-value "legacy-browser-imported")
    (let [store (idb/new-store "localforage" "keyvaluepairs" 2)
          records (atom [])]
      (p/let [_ ((:with-idb-store store)
                "readonly"
                (fn [object-store]
                  (let [request (.openCursor object-store)]
                    (set! (.-onsuccess request)
                          (fn []
                            (when-let [cursor (.-result request)]
                              (let [key (.-key cursor)]
                                (when (and (string? key) (string/starts-with? key "LSPUserDotRoot/"))
                                  (swap! records conj [key (bean/->clj (.-value cursor))])))
                              (.continue cursor)))))))
              _ ((:close! store))]
        (do
           (doseq [[key value] @records]
             (cond
               (string/ends-with? key "/installed-plugins-for-web/all.json")
               (doseq [[id plugin] value]
                 (import-document! "installed" (name id) plugin))
               (string/ends-with? key "/preferences.json")
               (import-document! "preferences" "all" value)
               :else
               (when-let [[_ id] (re-find #"/settings/([^/]+)\.json$" key)]
                 (import-document! "settings" id value))))
           (client-op/set-meta! "legacy-browser-imported" "true"))))))
