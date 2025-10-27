create table accounts
(
    id      bigint unsigned auto_increment
        primary key,
    balance decimal(10, 2) not null
);

INSERT INTO blog.accounts (id, balance) VALUES (1, 20.00);
INSERT INTO blog.accounts (id, balance) VALUES (2, 150.00);
