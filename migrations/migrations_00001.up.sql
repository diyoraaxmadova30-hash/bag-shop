CREATE TABLE users (
    id SERIAL PRIMARY  KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL,
    password VARCHAR(20) NOT NULL
     )

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(200) NOT NULL,
    price INT,
    picture VARCHAR(100)
    )

CREATE TABLE likes (
    id SERIAL PRIMARY KEY,
    product_id INT NOT NULL,
    user_id INT NOT NULL
)

CREATE TABLE message (
    id SERIAL PRIMARY KEY,
    content VARCHAR(100) NOT NULL, 
    chatid VARCHAR(100) NOT NULL
)

CREATE TABLE category (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    picture VARCHAR(100)NOT NULL
)

CREATE TABLE sale (
    id SERIAL PRIMARY KEY,
    orderid VARCHAR(100) NOT NULL,
    productid VARCHAR(100)NOT NULL,
    userid VARCHAR(100)NOT NULL
)

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    userid VARCHAR(100) NOT NULL,
    status VARCHAR(10) NOT NULL,
    createdat TIMESTAMP,
    deletedat TIMESTAMP,
    updatedat TIMESTAMP
)

CREATE TABLE cart(
    id VARCHAR(100) NOT NULL,
    userid VARCHAR(100) NOT NULL
)

CREATE TABLE cartitems(
    id SERIAL PRIMARY KEY,
    cartid VARCHAR(100) NOT NULL,
    productid VARCHAR(100) NOT NULL,
    amount INT
    )



CREATE TABLE orderitems (
    id SERIAL PRIMARY KEY,
    orderid VARCHAR(100) NOT NULL,
    product VARCHAR(100) NOT NULL,
    amount INTEGER,
    price INTEGER,
    createdat TIMESTAMP,
    deletedat TIMESTAMP,
    updatedat TIMESTAMP
)