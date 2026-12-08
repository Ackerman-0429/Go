-- 2026-12-08 为业务关联补充物理外键
--
-- 背景：项目最初按互联网工程惯例只在应用层维护关联，数据库没有外键。
-- 一旦绕过应用层（直接改库、脚本导入、第二个服务写入）就会产生孤儿数据。
-- 本脚本把业务规则落成数据库约束，应用层校验保留为第一道防线。
--
-- 策略：
--   从属关系（明细、评价、购物车）用 CASCADE，主记录删除时一并清理
--   主数据关系（商品-分类、订单-用户、明细-商品）用 RESTRICT，禁止删除以保留历史
--
-- 未加外键的三类：
--   category.parent_id        顶级分类用 0 作哨兵值，与自引用外键冲突
--   goods_review.goods_id     可由 order_item_id 推导的冗余字段
--   goods_review.order_id     同上
--
-- 执行前请先跑 tools/dbq/orphan_check.sql 确认没有孤儿数据，否则 ALTER 会失败。

ALTER TABLE goods
  ADD CONSTRAINT fk_goods_category FOREIGN KEY (category_id) REFERENCES category (id)
  ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE cart
  ADD CONSTRAINT fk_cart_user FOREIGN KEY (user_id) REFERENCES `user` (id)
  ON DELETE CASCADE ON UPDATE RESTRICT;

ALTER TABLE cart
  ADD CONSTRAINT fk_cart_goods FOREIGN KEY (goods_id) REFERENCES goods (id)
  ON DELETE CASCADE ON UPDATE RESTRICT;

ALTER TABLE orders
  ADD CONSTRAINT fk_orders_user FOREIGN KEY (user_id) REFERENCES `user` (id)
  ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE order_item
  ADD CONSTRAINT fk_item_order FOREIGN KEY (order_id) REFERENCES orders (id)
  ON DELETE CASCADE ON UPDATE RESTRICT;

ALTER TABLE order_item
  ADD CONSTRAINT fk_item_goods FOREIGN KEY (goods_id) REFERENCES goods (id)
  ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE goods_review
  ADD CONSTRAINT fk_review_order_item FOREIGN KEY (order_item_id) REFERENCES order_item (id)
  ON DELETE CASCADE ON UPDATE RESTRICT;

ALTER TABLE goods_review
  ADD CONSTRAINT fk_review_user FOREIGN KEY (user_id) REFERENCES `user` (id)
  ON DELETE RESTRICT ON UPDATE RESTRICT;
