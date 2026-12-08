-- 以下四条均应被数据库拒绝（外键生效的证明）

-- 期望 1452：商品指向不存在的分类
INSERT INTO goods (category_id, name, price, stock) VALUES (99999, 'fk-test-orphan', 1.00, 1);

-- 期望 1452：把已有商品的分类改成不存在的 ID
UPDATE goods SET category_id = 99999 WHERE id = 5;

-- 期望 1451：删除被订单引用的商品
DELETE FROM goods WHERE id = 5;

-- 期望 1451：删除下辖商品的分类
DELETE FROM category WHERE id = 3;

-- 复核：数据未被改动
SELECT (SELECT COUNT(*) FROM goods) AS goods_count,
       (SELECT COUNT(*) FROM category) AS category_count,
       (SELECT category_id FROM goods WHERE id = 5) AS goods5_category;
