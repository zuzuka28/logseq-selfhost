(ns frontend.worker.profile-sync.merge-test
  (:require [cljs.test :refer [deftest is testing]]
            [frontend.worker.profile-sync.merge :as merge]))

(deftest concurrent-profile-updates
  (testing "different settings merge without dropping either device's update"
    (is (= {:value {:theme "dark" :size 18}}
           (merge/merge-value {:theme "light" :size 12}
                              {:theme "dark" :size 12}
                              {:theme "light" :size 18}))))
  (testing "the same field retains the local value and reports a conflict"
    (is (= {:value {:answer 42} :conflict? true}
           (merge/merge-value {:answer 7} {:answer 42} {:answer 99})))))

(deftest deletions-and-retries
  (testing "unchanged local documents accept deletion"
    (is (= {:value nil} (merge/merge-value {:answer 7} {:answer 7} nil))))
  (testing "an offline update cannot silently resurrect a deleted document"
    (is (:conflict? (merge/merge-value {:answer 7} {:answer 42} nil))))
  (testing "identical concurrent changes are idempotent"
    (is (= {:value {:answer 42}}
           (merge/merge-value {:answer 7} {:answer 42} {:answer 42})))))

(deftest nested-field-deletion
  (is (= {:value {:nested {:b 3}}}
         (merge/merge-value {:nested {:a 1 :b 2}}
                            {:nested {:b 2}}
                            {:nested {:a 1 :b 3}}))))
