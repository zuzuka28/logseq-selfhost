(ns frontend.selfhost.resources
  "Prepare transient SDK package URLs while persisting original package metadata."
  (:require [clojure.string :as string]))

(defonce *grant (atom nil))

(defn encode-key
  [value]
  (-> (js/btoa (apply str (map #(js/String.fromCharCode %) (.encode (js/TextEncoder.) value))))
      (string/replace "+" "-") (string/replace "/" "_") (string/replace #"=+$" "")))

(defn decode-key
  [value]
  (let [raw (js/atob (-> value (string/replace "-" "+") (string/replace "_" "/")))
        bytes (js/Uint8Array. (count raw))]
    (doseq [i (range (count raw))] (aset bytes i (.charCodeAt raw i)))
    (.decode (js/TextDecoder.) bytes)))

(defn resource-url
  [base path version]
  (let [url (js/URL. path (str (string/replace base #"/+$" "") "/"))]
    (when-not (= "https:" (.-protocol url))
      (throw (ex-info "Web plugins must use HTTPS." {})))
    (str (.-origin js/location) "/selfhost/plugin-assets/" @*grant "/"
         (encode-key (js/JSON.stringify #js {:url (.-origin url) :version (or version "")}))
         (.-pathname url) (.-search url) (.-hash url))))

(defn source-package [package] (or (:_selfhostSource package) package))

(defn prepare-plugin
  [{:keys [url webPkg] :as plugin}]
  (if-not webPkg
    plugin
    (let [source (source-package webPkg)
          version (:version source)
          base (or (:installedFromUserWebUrl source)
                   (str "https://pub-80f42b85b62c40219354a834fcf2bbfa.r2.dev/"
                        (or (:repo source) url) "/" version))
          root (resource-url base "" version)
          entry (or (get-in source [:logseq :entry]) (get-in source [:logseq :main]) (:main source))
          entry-url (when entry (js/URL. entry (str (string/replace base #"/+$" "") "/")))
          relative-entry (when entry-url
                           (let [proxied (resource-url base entry version)]
                             (when-not (string/starts-with? proxied root)
                               (throw (ex-info "Plugin entry must belong to its package directory." {})))
                             (subs proxied (count root))))
          package (-> source
                      (assoc :_selfhostSource source
                             :installedFromUserWebUrl (string/replace root #"/$" ""))
                      (update :logseq dissoc :devEntry))
          package (cond-> package
                    relative-entry
                    (assoc-in [:logseq :entry]
                              (string/replace relative-entry #"\.(m?js)(?=\?|#|$)" ".$1.selfhost.html")))
          prepare-theme (fn [theme]
                          (cond-> theme (:url theme) (update :url #(resource-url base % version))))
          package (cond-> package
                    (map? (get-in package [:logseq :theme])) (update-in [:logseq :theme] prepare-theme)
                    (seq (get-in package [:logseq :themes])) (update-in [:logseq :themes] #(mapv prepare-theme %)))]
      (assoc plugin :webPkg package))))
