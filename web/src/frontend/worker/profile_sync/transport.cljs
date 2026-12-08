(ns frontend.worker.profile-sync.transport
  "Session-authenticated profile synchronization transport."
  (:require [cljs-bean.core :as bean]
            [frontend.worker.profile-sync.client-op :as client-op]
            [promesa.core :as p]))

(defn request
  [path & [body]]
  (p/let [response (js/fetch (str "/selfhost/profile-sync/" path)
                             (clj->js (cond-> {:credentials "same-origin" :cache "no-store"
                                               :signal (js/AbortSignal.timeout 15000)}
                                        body (assoc :method "POST" :headers {"Content-Type" "application/json"}
                                                    :body (client-op/encode body)))))
          _ (when-not (.-ok response)
              (throw (ex-info "Profile synchronization is unavailable. Local changes are retained."
                              {:status (.-status response)})))
          data (.json response)]
    (bean/->clj data)))

(defn operation-payload
  [operation]
  (cond-> {:id (:id operation) :category (:category operation) :key (:key operation)
           :baseRevision (:base_revision operation) :deleted (nil? (:data operation))}
    (:data operation) (assoc :data (client-op/decode (:data operation)))))
