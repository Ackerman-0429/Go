-- 1. 关联字段类型是否与外键要求一致（必须完全匹配）
SELECT CONCAT(TABLE_NAME, '.', COLUMN_NAME, '  ->  ', COLUMN_TYPE, IF(IS_NULLABLE='YES',' NULL',' NOT NULL')) AS field_type
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = 'gfstudy'
  AND COLUMN_NAME IN ('id','user_id','goods_id','order_id','order_item_id','category_id','parent_id')
ORDER BY TABLE_NAME, COLUMN_NAME;

-- 2. goods.category_id -> category.id
SELECT g.id AS goods_id, g.category_id
FROM goods g LEFT JOIN category c ON g.category_id = c.id
WHERE c.id IS NULL;

-- 3. cart.user_id -> user.id
SELECT c.id AS cart_id, c.user_id
FROM cart c LEFT JOIN `user` u ON c.user_id = u.id
WHERE u.id IS NULL;

-- 4. cart.goods_id -> goods.id
SELECT c.id AS cart_id, c.goods_id
FROM cart c LEFT JOIN goods g ON c.goods_id = g.id
WHERE g.id IS NULL;

-- 5. orders.user_id -> user.id
SELECT o.id AS order_id, o.user_id
FROM orders o LEFT JOIN `user` u ON o.user_id = u.id
WHERE u.id IS NULL;

-- 6. order_item.order_id -> orders.id
SELECT i.id AS item_id, i.order_id
FROM order_item i LEFT JOIN orders o ON i.order_id = o.id
WHERE o.id IS NULL;

-- 7. order_item.goods_id -> goods.id
SELECT i.id AS item_id, i.goods_id, i.goods_name
FROM order_item i LEFT JOIN goods g ON i.goods_id = g.id
WHERE g.id IS NULL;

-- 8. goods_review.order_item_id -> order_item.id
SELECT r.id AS review_id, r.order_item_id
FROM goods_review r LEFT JOIN order_item i ON r.order_item_id = i.id
WHERE i.id IS NULL;

-- 9. goods_review.user_id -> user.id
SELECT r.id AS review_id, r.user_id
FROM goods_review r LEFT JOIN `user` u ON r.user_id = u.id
WHERE u.id IS NULL;

-- 10. category.parent_id -> category.id（0 表示顶级，不算孤儿）
SELECT c.id AS category_id, c.parent_id
FROM category c LEFT JOIN category p ON c.parent_id = p.id
WHERE c.parent_id <> 0 AND p.id IS NULL;
