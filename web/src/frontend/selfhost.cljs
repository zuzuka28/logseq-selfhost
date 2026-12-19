(ns frontend.selfhost
  "Minimal Authentik authentication adapter for the native Logseq client."
  (:require [cljs-bean.core :as bean]
            [goog.crypt.base64 :as base64]
            [promesa.core :as p]))

(defn initialize!
  []
  (p/let [response (js/fetch "/selfhost/session" #js {:credentials "same-origin" :cache "no-store"})
          _ (when-not (.-ok response)
              (throw (ex-info "Please sign in again through Authentik." {})))
          tokens (p/then (.json response) bean/->clj)
          payload (-> (:id_token tokens) (.split ".") (aget 1) (base64/decodeString true) js/JSON.parse)
          user-id (.-sub payload)
          previous (.getItem js/localStorage "selfhost-user-id")]
    (when (and previous (not= previous user-id))
      (throw (ex-info "This browser contains another user's local graphs. Sign in as that user and synchronize before signing out." {})))
    (.setItem js/localStorage "selfhost-user-id" user-id)
    (.setItem js/localStorage "sync-server-url" (.-origin js/location))
    (doseq [[key token] [["id-token" (:id_token tokens)]
                        ["access-token" (:access_token tokens)]
                        ["refresh-token" (:refresh_token tokens)]]]
      (.setItem js/localStorage key token))
    true))

(defn logout!
  []
  (.assign js/location "/selfhost/logout"))
