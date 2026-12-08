(ns frontend.worker.profile-sync.merge
  "Three-way merge of opaque profile documents. Deletion is a document value.")

(def missing ::missing)

(defn merge-value
  [base local remote]
  (cond
    (= local base) {:value remote}
    (= remote base) {:value local}
    (= local remote) {:value local}
    (and (map? base) (map? local) (map? remote))
    (reduce
     (fn [{:keys [conflict?] :as result} key]
       (let [{:keys [value] :as merged} (merge-value (get base key missing)
                                                   (get local key missing)
                                                   (get remote key missing))]
         (cond-> result
           (not= value missing) (assoc-in [:value key] value)
           (or conflict? (:conflict? merged)) (assoc :conflict? true))))
     {:value {}}
     (into #{} (concat (keys base) (keys local) (keys remote))))
    :else {:value local :conflict? true}))
