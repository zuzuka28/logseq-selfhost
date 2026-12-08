(ns frontend.worker.profile-worker
  "Profile worker with Logseq's shared-service election and thread RPC."
  (:require ["comlink" :as Comlink]
            [frontend.common.thread-api :as thread-api]
            [frontend.worker.handler.profile]
            [frontend.worker.platform :as platform]
            [frontend.worker.platform.browser :as browser]
            [frontend.worker.profile-sync :as sync]
            [frontend.worker.shared-service :as shared-service]
            [promesa.core :as p]))

(defonce *service (atom nil))

(defn init
  []
  (.importScripts js/self "worker.js")
  (platform/set-platform! (browser/browser-platform))
  (Comlink/expose
   #js {"initialize"
        (fn [user-id]
          (p/let [service (shared-service/<create-service
                          (str "selfhost-profile-" user-id)
                          #js {"remoteInvoke" thread-api/remote-function}
                          (fn [_] (sync/start! user-id))
                          [:profile/state :profile/changed]
                          {:import? false})
                  _ (get-in service [:status :ready])]
            (reset! *service service)
            true))
        "remoteInvoke"
        (fn [method args]
          (js-invoke (:proxy @*service) "remoteInvoke" #js [method args]))}))
