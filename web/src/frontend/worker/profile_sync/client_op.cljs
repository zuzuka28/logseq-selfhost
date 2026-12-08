(ns frontend.worker.profile-sync.client-op
  "Durable profile documents, operations and conflicts in a private SQLite database."
  (:require [cljs-bean.core :as bean]
            [frontend.worker.platform :as platform]
            [frontend.worker.profile-sync.merge :as merge]
            [promesa.core :as p]))

(defonce *db (atom nil))

(defn encode [value] (js/JSON.stringify (clj->js value)))
(defn decode [value] (when value (bean/->clj (js/JSON.parse value))))

(defn query
  [sql & bindings]
  (let [rows (.exec @*db #js {:sql sql :bind (clj->js bindings)
                             :rowMode "object" :returnValue "resultRows"})]
    ;; SQLite rows have no Object prototype and are not recognized by cljs-bean.
    (mapv (fn [row]
            (into {} (map (fn [key] [(keyword key) (aget row key)]))
                  (js/Object.keys row)))
          rows)))

(defn transaction!
  [f]
  (let [result (volatile! nil)]
    (.transaction @*db #(vreset! result (f)))
    @result))

(defn open!
  [user-id]
  (p/let [adapter (platform/current)
          sqlite ((get-in adapter [:sqlite :init!]))
          pool ((get-in adapter [:storage :install-opfs-pool]) sqlite (str "selfhost-profile-" user-id))
          db ((get-in adapter [:sqlite :open-db]) {:sqlite sqlite :pool pool :path "/profile.sqlite"})]
    (reset! *db db)
    (.exec db "CREATE TABLE IF NOT EXISTS documents(category TEXT,key TEXT,revision INTEGER NOT NULL DEFAULT 0,remote TEXT,data TEXT,PRIMARY KEY(category,key));
CREATE TABLE IF NOT EXISTS client_ops(seq INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT UNIQUE,category TEXT,key TEXT,base_revision INTEGER,base TEXT,data TEXT,sent INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS conflicts(id TEXT PRIMARY KEY,category TEXT,key TEXT,base TEXT,local TEXT,remote TEXT);
CREATE TABLE IF NOT EXISTS sync_meta(key TEXT PRIMARY KEY,value TEXT);")
    nil))

(defn meta-value [key] (some-> (first (query "SELECT value FROM sync_meta WHERE key=?" key)) :value))
(defn set-meta! [key value] (query "INSERT INTO sync_meta(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value" key (str value)))
(defn cursor [] (js/parseInt (or (meta-value "cursor") "0")))
(defn document [category key] (first (query "SELECT * FROM documents WHERE category=? AND key=?" category key)))
(defn load-document [category key] (some-> (document category key) :data decode))
(defn list-documents [category] (into {} (map (juxt :key (comp decode :data))) (query "SELECT key,data FROM documents WHERE category=? AND data IS NOT NULL ORDER BY key" category)))
(defn pending [] (:n (first (query "SELECT COUNT(*) AS n FROM client_ops"))))
(defn conflicts [] (:n (first (query "SELECT COUNT(*) AS n FROM conflicts"))))
(defn status [] {:pending (pending) :conflicts (conflicts) :cursor (cursor)})

(defn mutate!
  [category key value]
  (transaction!
   (fn []
     (let [before (document category key)
           resolving? (seq (query "SELECT id FROM conflicts WHERE category=? AND key=?" category key))
           base (if resolving? (:remote before) (:data before))
           data (when (some? value) (encode value))]
       (when (not= (decode (:data before)) value)
         (when resolving?
           (query "DELETE FROM client_ops WHERE category=? AND key=? AND sent=0" category key)
           (query "DELETE FROM conflicts WHERE category=? AND key=?" category key))
         (query "INSERT INTO client_ops(id,category,key,base_revision,base,data) VALUES(?,?,?,?,?,?)"
                (str (random-uuid)) category key (or (:revision before) 0) base data)
         (query "INSERT INTO documents(category,key,data) VALUES(?,?,?) ON CONFLICT(category,key) DO UPDATE SET data=excluded.data"
                category key data)))))
  value)

(defn- retain-conflict!
  [operation remote]
  (query "INSERT OR REPLACE INTO conflicts(id,category,key,base,local,remote) VALUES(?,?,?,?,?,?)"
         (:id operation) (:category operation) (:key operation) (:base operation) (:data operation) remote)
  (query "DELETE FROM client_ops WHERE id=?" (:id operation)))

(defn next-operation!
  "Freeze a request before network I/O; retries preserve its ID and exact payload."
  []
  (transaction!
   (fn []
     (when-let [operation (first (query "SELECT o.* FROM client_ops o WHERE NOT EXISTS(SELECT 1 FROM conflicts c WHERE c.category=o.category AND c.key=o.key) ORDER BY seq LIMIT 1"))]
       (if (= 1 (:sent operation))
         operation
         (let [current (document (:category operation) (:key operation))
               merged (merge/merge-value (decode (:base operation)) (decode (:data operation)) (decode (:remote current)))
               data (when (some? (:value merged)) (encode (:value merged)))]
           (if (:conflict? merged)
             (do (retain-conflict! operation (:remote current)) nil)
             (do
               (query "UPDATE client_ops SET base_revision=?,base=?,data=?,sent=1 WHERE id=?"
                      (:revision current) (:remote current) data (:id operation))
               (assoc operation :base_revision (:revision current) :base (:remote current) :data data :sent 1)))))))))

(defn apply-change!
  [{:keys [category key revision deleted data]}]
  (let [current (document category key)
        remote (when-not deleted (encode data))]
    (when (> revision (or (:revision current) 0))
      (query "INSERT INTO documents(category,key,revision,remote) VALUES(?,?,?,?) ON CONFLICT(category,key) DO UPDATE SET revision=excluded.revision,remote=excluded.remote"
             category key revision remote)
      (when (and (empty? (query "SELECT id FROM client_ops WHERE category=? AND key=?" category key))
                 (empty? (query "SELECT id FROM conflicts WHERE category=? AND key=?" category key)))
        (query "UPDATE documents SET data=? WHERE category=? AND key=?" remote category key)))))

(defn apply-page!
  [{:keys [changes cursor]}]
  (transaction! #(do (doseq [change changes] (apply-change! change)) (set-meta! "cursor" cursor))))

(defn acknowledge!
  [operation {:keys [conflict change]}]
  (transaction!
   (fn []
     (query "DELETE FROM client_ops WHERE id=?" (:id operation))
     (when conflict
       (let [remote (when-not (:deleted change) (encode (:data change)))
             merged (merge/merge-value (decode (:base operation)) (decode (:data operation)) (decode remote))]
         (if (:conflict? merged)
           (retain-conflict! operation remote)
           (query "INSERT INTO client_ops(id,category,key,base_revision,base,data) VALUES(?,?,?,?,?,?)"
                  (str (random-uuid)) (:category operation) (:key operation) (:revision change) remote
                  (when (some? (:value merged)) (encode (:value merged)))))))
     (apply-change! change)
     ;; An already-pulled acknowledgement still needs to release the local overlay.
     (when (and (empty? (query "SELECT id FROM client_ops WHERE category=? AND key=?" (:category operation) (:key operation)))
                (empty? (query "SELECT id FROM conflicts WHERE category=? AND key=?" (:category operation) (:key operation))))
       (query "UPDATE documents SET data=remote WHERE category=? AND key=?" (:category operation) (:key operation))))))
