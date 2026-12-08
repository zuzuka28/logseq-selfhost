(ns frontend.selfhost
  "Stable self-hosted integration points outside the upstream implementation."
  (:require [cljs-bean.core :as bean]
            [clojure.string :as string]
            [frontend.config :as config]
            [frontend.handler.db-based.sync :as sync]
            [frontend.handler.plugin :as plugin]
            [frontend.handler.repo :as repo]
            [frontend.handler.user :as user]
            [frontend.persist-db :as persist-db]
            [frontend.state :as state]
            [promesa.core :as p]))

(defn- sync-auth!
  []
  (p/let [_ (user/<ensure-id&access-token!)
          _ (state/<invoke-db-worker :thread-api/set-db-sync-config
                                    {:enabled? true
                                     :ws-url (config/db-sync-ws-url)
                                     :http-base (config/db-sync-http-base)})]
    (let [payload (select-keys (state/get-state)
                               [:git/current-repo :config :auth/id-token
                                :auth/access-token :auth/refresh-token
                                :auth/oauth-token-url :user/info])]
      (state/<invoke-db-worker :thread-api/sync-app-state
                              (cond-> payload
                                (nil? (:git/current-repo payload)) (dissoc :git/current-repo))))))

(defn- create-graph!
  [graph-name encrypted?]
  (let [graph-name (string/trim graph-name)]
    (when (or (string/blank? graph-name) (re-find #"[\\/:*?\"<>|#]" graph-name))
      (throw (js/Error. "Enter a valid graph name.")))
    (when (repo/graph-already-exists? graph-name)
      (throw (js/Error. "A graph with this name already exists.")))
    (p/let [_ (sync-auth!)
            _ (when encrypted?
                (state/<invoke-db-worker :thread-api/db-sync-ensure-user-rsa-keys))
            graph (repo/new-db! graph-name {:creating-remote-graph? true})
            _ (when-not graph (throw (js/Error. "Could not create the graph.")))
            _ (sync/<rtc-create-graph-and-start-sync! graph encrypted?)]
      graph)))

(defn- open-graph!
  [id]
  (if-let [graph (first (filter #(= id (:url %))
                                (repo/combine-local-&-remote-graphs
                                 (state/get-repos) (state/get-rtc-graphs))))]
    (if (or (:root graph) (not (:rtc-graph? graph)))
      (p/resolved (state/pub-event! [:graph/switch id]))
      (p/let [_ (persist-db/<open-and-fetch-schema id {:sync-download-graph? true})
              _ (sync/<rtc-download-graph! (:GraphName graph) (:GraphUUID graph) (:graph-e2ee? graph))]
        (state/pub-event! [:graph/switch id {:rtc-download? true}])))
    (p/rejected (js/Error. "The graph is unavailable."))))

(defn- list-graphs
  []
  (p/let [_ (sync-auth!)
          _ (sync/<get-remote-graphs)]
    (bean/->js
     (map (fn [graph] {:id (:url graph)
                      :name (config/db-graph-name (:url graph))
                      :current (= (:url graph) (state/get-current-repo))})
          (repo/combine-local-&-remote-graphs (state/get-repos) (state/get-rtc-graphs))))))

(defn open-startup-graph!
  "Restore a server graph or ask for a name; never create a new demo graph."
  []
  (p/let [_ (sync-auth!)
          remotes (sync/<get-remote-graphs)
          selected (when (seq remotes)
                     ((aget js/window "logseqSelfhostChooseGraph")
                      (bean/->js (map (fn [graph] {:id (:url graph) :name (:GraphName graph)}) remotes))))]
    (if selected
      (open-graph! selected)
      (p/let [_ ((aget js/window "logseqSelfhostAskGraph") create-graph!)]
        (state/get-current-repo)))))

(defn install!
  []
  ((aget js/window "logseqSelfhostMount")
   #js {:list list-graphs
        :create create-graph!
        :open open-graph!
        :plugins plugin/goto-plugins-dashboard!}))
