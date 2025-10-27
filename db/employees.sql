create table employees
(
    id         bigint unsigned auto_increment
        primary key,
    name       varchar(30) not null,
    salary     int         not null,
    department varchar(50) not null
);

INSERT INTO blog.employees (id, name, salary, department) VALUES (1, '张三', 5000, '销售部');
INSERT INTO blog.employees (id, name, salary, department) VALUES (2, '李四', 8000, '技术部');
INSERT INTO blog.employees (id, name, salary, department) VALUES (3, '昭武', 10000, '技术部');
