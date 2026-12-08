(ns frontend.selfhost
  "Authentication bootstrap and native server-graph startup."
  (:require [cljs-bean.core :as bean]
            [frontend.config :as config]
            [frontend.handler.db-based.sync :as sync]
            [frontend.handler.profile :as profile]
            [frontend.handler.repo :as repo]
            [frontend.handler.route :as route]
            [frontend.handler.user :as user]
            [frontend.selfhost.resources :as resources]
            [frontend.state :as state]
            [promesa.core :as p]))

(defn- request [path]
  (p/let [response (js/fetch path #js {:credentials "same-origin" :cache "no-store"})]
    (when-not (.-ok response) (throw (ex-info "Please sign in again through Authentik." {})))
    (p/let [value (.json response)] (bean/->clj value))))

(defn initialize!
  []
  (p/let [tokens (request "/selfhost/session")
          payload (user/parse-jwt (:id_token tokens))
          previous (.getItem js/localStorage "selfhost-user-id")
          _ (when (and previous (not= previous (:sub payload)))
              (throw (ex-info "This browser contains another user's local graphs. Sign in as that user and synchronize before signing out." {})))
          _ (.setItem js/localStorage "selfhost-user-id" (:sub payload))
          _ (.setItem js/localStorage "sync-server-url" (.-origin js/location))
          _ (doseq [[key token] [["id-token" (:id_token tokens)] ["access-token" (:access_token tokens)] ["refresh-token" (:refresh_token tokens)]]]
              (.setItem js/localStorage key token))
          grant (request "/selfhost/plugin-grant")
          _ (reset! resources/*grant (:grant grant))
          _ (profile/initialize! (:sub payload))]
    true))

(defn- sync-auth!
  []
  (p/let [_ (user/<ensure-id&access-token!)
          _ (state/<invoke-db-worker :thread-api/set-db-sync-config
                                     {:enabled? true :ws-url (config/db-sync-ws-url) :http-base (config/db-sync-http-base)})]
    (let [payload (select-keys (state/get-state) [:git/current-repo :config :auth/id-token :auth/access-token :auth/refresh-token :auth/oauth-token-url :user/info])]
      (state/<invoke-db-worker :thread-api/sync-app-state (cond-> payload (nil? (:git/current-repo payload)) (dissoc :git/current-repo))))))

(defn open-startup-graph!
  []
  (p/let [_ (sync-auth!)
          remotes (sync/<get-remote-graphs)]
    (cond
      (= 1 (count remotes))
      (let [{:keys [GraphName GraphUUID GraphSchemaVersion graph-e2ee?]} (first remotes)]
        (state/pub-event! [:rtc/download-remote-graph GraphName GraphUUID GraphSchemaVersion graph-e2ee?]))
      (seq remotes) (route/redirect-to-all-graphs)
      :else
      (p/let [_ (state/<invoke-db-worker :thread-api/db-sync-ensure-user-rsa-keys)
              graph (repo/new-db! config/demo-repo {:creating-remote-graph? true})
              _ (when-not graph (throw (ex-info "Could not create the initial graph." {})))
              _ (sync/<rtc-create-graph-and-start-sync! graph true)]
        graph))))
