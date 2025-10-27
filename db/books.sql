create table books
(
    id     bigint unsigned auto_increment
        primary key,
    title  varchar(100) not null,
    author varchar(30)  not null,
    price  tinyint      not null
);

INSERT INTO blog.books (id, title, author, price) VALUES (1, '金瓶梅', '唐山', 80);
INSERT INTO blog.books (id, title, author, price) VALUES (2, '一路向西', '王晶', 100);
