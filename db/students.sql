create table students
(
    id    bigint unsigned auto_increment
        primary key,
    name  varchar(30) not null,
    age   tinyint     not null,
    grade varchar(50) not null
);

INSERT INTO blog.students (id, name, age, grade) VALUES (1, '张三', 20, '四年级');
