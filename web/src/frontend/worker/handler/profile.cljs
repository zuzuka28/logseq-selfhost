(ns frontend.worker.handler.profile
  "Profile operations exposed through the native thread API contract."
  (:require [frontend.common.thread-api :refer [def-thread-api]]
            [frontend.worker.profile-sync :as sync]
            [frontend.worker.profile-sync.client-op :as client-op]))

(def-thread-api :thread-api/profile-load [category key] (client-op/load-document category key))
(def-thread-api :thread-api/profile-list [category] (client-op/list-documents category))
(def-thread-api :thread-api/profile-status [] (client-op/status))
(def-thread-api :thread-api/profile-flush [] (sync/flush!))
(def-thread-api :thread-api/profile-stop [] (sync/stop!))
(def-thread-api :thread-api/profile-mutate [category key value]
  (let [result (client-op/mutate! category key value)]
    (sync/broadcast!)
    (sync/wake!)
    result))
