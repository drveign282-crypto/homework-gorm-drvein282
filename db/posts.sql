create table posts
(
    id      bigint unsigned auto_increment
        primary key,
    title   varchar(100)    not null,
    content text            not null,
    user_id bigint unsigned not null,
    status  varchar(30)     not null,
    constraint fk_users_posts
        foreign key (user_id) references users (id)
);

INSERT INTO blog.posts (id, title, content, user_id, status) VALUES (1, '文章一', 'h奥尼尔', 1, '');
INSERT INTO blog.posts (id, title, content, user_id, status) VALUES (2, '文章二', '詹姆斯科比', 2, '无评论');
INSERT INTO blog.posts (id, title, content, user_id, status) VALUES (3, '文章三', 's吗多发发发', 1, '');
INSERT INTO blog.posts (id, title, content, user_id, status) VALUES (7, '测试文章', '这是一个测试文章', 1, '');
