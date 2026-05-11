-- Створюємо базу даних
CREATE DATABASE IF NOT EXISTS piszshop_db;
USE piszshop_db;

-- Створюємо таблицю
CREATE TABLE IF NOT EXISTS products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price INT NOT NULL,
    img VARCHAR(255)
);

-- Заповнюємо цінами (додаємо / перед images для надійності)
INSERT INTO products (id, name, price, img) VALUES 
(1, 'PitBull shirt', 1000, 'images/pb1.jpg'),
(2, 'Ecko Unltd shirt', 600, 'images/ecko1.jpg'),
(3, 'South Pole shirt', 500, 'images/sp1.jpg'),
(4, 'Yakuza shirt', 650, 'images/ya1.jpg')
ON DUPLICATE KEY UPDATE 
    price=VALUES(price), 
    img=VALUES(img); -- Оновлюємо також шлях до картинки, якщо він змінився
