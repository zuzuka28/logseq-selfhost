(ns frontend.selfhost.plugins
  "Native plugin APIs backed by the local synchronized user profile."
  (:require [cljs-bean.core :as bean]
            [frontend.handler.profile :as profile]
            [frontend.selfhost.resources :as resources]
            [goog.crypt.base64 :as base64]
            [promesa.core :as p]))

(defn- key-name [key] (if (keyword? key) (name key) (str key)))
(defn- storage-key [plugin file] (js/JSON.stringify #js [plugin file]))

(defn load-preferences [] (p/let [data (profile/load! "preferences" "all")] (bean/->js (or data {}))))
(defn save-preferences [data] (profile/save! "preferences" "all" (bean/->clj data)))
(defn load-settings [key] (p/let [data (profile/load! "settings" (key-name key))] #js [(str "profile:" (key-name key)) (bean/->js (or data {}))]))
(defn save-settings
  [key data]
  (let [id (key-name key)
        value (bean/->clj data)]
    (if (profile/settings-echo? id value)
      (p/resolved data)
      (p/let [saved (profile/save! "settings" id value)] (bean/->js saved)))))
(defn delete-settings [key] (profile/delete! "settings" (key-name key)))
(defn load-installed [] (p/let [data (profile/list! "installed")] (bean/->js data)))
(defn save-installed [plugin & [remove?]]
  (let [value (bean/->clj plugin)
        id (key-name (or (:key value) (:id value)))
        record (-> (select-keys value [:url :theme])
                   (assoc :key id :webPkg (resources/source-package (:webPkg value))))]
    (if remove? (profile/delete! "installed" id) (profile/save! "installed" id record))))
(defn delete-installed [key] (profile/delete! "installed" (key-name key)))

(defn storage-write [plugin file content]
  (p/let [bytes (cond
                 (string? content) nil
                 (instance? js/Blob content) (.arrayBuffer content)
                 (instance? js/ArrayBuffer content) content
                 (js/ArrayBuffer.isView content) (.slice (.-buffer content) (.-byteOffset content) (+ (.-byteOffset content) (.-byteLength content)))
                 :else nil)
          value (if bytes {:binary true :data (base64/encodeByteArray (js/Uint8Array. bytes))}
                    {:binary false :data (if (string? content) content (str content))})
          _ (profile/save! "storage" (storage-key plugin file) value)]
    file))
(defn storage-read [plugin file]
  (p/let [value (profile/load! "storage" (storage-key plugin file))]
    (when-not value (throw (ex-info "Plugin file does not exist." {})))
    (if (:binary value)
      (if (string? (:data value))
        (base64/decodeStringToUint8Array (:data value))
        (js/Uint8Array.from (clj->js (:data value))))
      (:data value))))
(defn storage-delete [plugin file] (profile/delete! "storage" (storage-key plugin file)))
(defn storage-exists [plugin file] (p/let [value (profile/load! "storage" (storage-key plugin file))] (some? value)))
(defn storage-list [plugin]
  (p/let [values (profile/list! "storage")]
    (clj->js (keep (fn [[key _]] (let [[owner file] (bean/->clj (js/JSON.parse key))] (when (= owner plugin) file))) values))))
(defn storage-clear [plugin]
  (p/let [files (storage-list plugin)] (p/all (map #(storage-delete plugin %) (array-seq files)))))
