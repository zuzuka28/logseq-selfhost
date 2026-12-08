(ns frontend.worker.profile-sync.client-op-test
  (:require ["node:sqlite" :refer [DatabaseSync]]
            [cljs.test :refer [async deftest is]]
            [frontend.worker.platform :as platform]
            [frontend.worker.profile-sync.client-op :as client-op]
            [promesa.core :as p]))

(defn- sqlite-adapter
  [^js database]
  #js {:exec (fn [^js options]
               (if (string? options)
                 (.exec database options)
                 (let [^js statement (.prepare database (.-sql options))]
                   (js/Reflect.apply (.-all statement) statement (or (.-bind options) #js [])))))
       :transaction (fn [f]
                      (.exec database "BEGIN")
                      (try
                        (let [result (f)]
                          (.exec database "COMMIT")
                          result)
                        (catch :default error
                          (.exec database "ROLLBACK")
                          (throw error))))})

(defn- with-profile
  [check done]
  (let [database (DatabaseSync. ":memory:")
        adapter (sqlite-adapter database)
        adapter-platform {:env {} :kv {} :broadcast {} :websocket {} :crypto {} :timers {}
                          :sqlite {:init! (fn [] nil) :open-db (fn [_] adapter)}
                          :storage {:install-opfs-pool (fn [_ _] nil)}}]
    (platform/set-platform! adapter-platform)
    (-> (client-op/open! "fixture")
        (p/then (fn [_] (check)))
        (p/catch (fn [error] (is false (str error))))
        (p/finally #(do (.close database) (reset! client-op/*db nil) (done))))))

(defn- remote!
  [revision data]
  (client-op/apply-page! {:cursor revision
                          :changes [{:revision revision :category "settings" :key "fixture"
                                     :data data :deleted false}]}))

(deftest loads-sqlite-rows-without-an-object-prototype
  (async done
    (with-profile
      #(do (client-op/mutate! "settings" "fixture" {:answer 42})
           (is (= {:answer 42} (client-op/load-document "settings" "fixture")))
           (is (= 1 (client-op/pending))))
      done)))

(deftest unchanged-sdk-writes-preserve-conflicts
  (async done
    (with-profile
      #(do (remote! 1 {:answer 7})
           (client-op/mutate! "settings" "fixture" {:answer 66})
           (remote! 2 {:answer 67})
           (is (nil? (client-op/next-operation!)))
           (is (= 1 (client-op/conflicts)))
           (client-op/mutate! "settings" "fixture" {:answer 66})
           (is (= 1 (client-op/conflicts)))
           (is (= {:answer 66} (client-op/load-document "settings" "fixture")))
           (client-op/mutate! "settings" "fixture" {:answer 68})
           (is (zero? (client-op/conflicts)))
           (is (= {:answer 68} (client-op/decode (:data (client-op/next-operation!))))))
      done)))

(deftest retries-preserve-the-frozen-operation
  (async done
    (with-profile
      #(do (remote! 1 {:answer 7})
           (client-op/mutate! "settings" "fixture" {:answer 42})
           (let [operation (client-op/next-operation!)]
             (remote! 2 {:answer 99})
             (is (= operation (client-op/next-operation!)))))
      done)))

(deftest merges-independent-fields-before-sending
  (async done
    (with-profile
      #(do (remote! 1 {:local 1 :remote 1})
           (client-op/mutate! "settings" "fixture" {:local 2 :remote 1})
           (remote! 2 {:local 1 :remote 2})
           (let [operation (client-op/next-operation!)]
             (is (= 2 (:base_revision operation)))
             (is (= {:local 2 :remote 2} (client-op/decode (:data operation))))))
      done)))
