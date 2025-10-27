create table users
(
    id       bigint unsigned auto_increment
        primary key,
    name     varchar(30)  not null,
    email    varchar(50)  not null,
    password varchar(100) not null
);

INSERT INTO blog.users (id, name, email, password, comments_count) VALUES (1, '张三', '123@qq.com', '123', 1);
INSERT INTO blog.users (id, name, email, password, comments_count) VALUES (2, '李四', '456@qq.com', '123', 0);
