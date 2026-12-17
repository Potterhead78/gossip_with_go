-- ==========================================
-- 1. USERS
-- ==========================================

INSERT INTO users (username, passwordHash, createdAt) VALUES
('alice_dev', '$2b$12$dummy_hash_alice', NOW() - INTERVAL '90 days'),
('bob_smith', '$2b$12$dummy_hash_bob', NOW() - INTERVAL '85 days'),
('charlie99', '$2b$12$dummy_hash_charlie', NOW() - INTERVAL '80 days'),
('diana_codes', '$2b$12$dummy_hash_diana', NOW() - INTERVAL '75 days'),
('ethan_w', '$2b$12$dummy_hash_ethan', NOW() - INTERVAL '70 days'),
('fiona_design', '$2b$12$dummy_hash_fiona', NOW() - INTERVAL '65 days'),
('george_dev', '$2b$12$dummy_hash_george', NOW() - INTERVAL '60 days'),
('hannah23', '$2b$12$dummy_hash_hannah', NOW() - INTERVAL '55 days'),
('ivan_tech', '$2b$12$dummy_hash_ivan', NOW() - INTERVAL '50 days'),
('julia_art', '$2b$12$dummy_hash_julia', NOW() - INTERVAL '45 days'),
('kevin_codes', '$2b$12$dummy_hash_kevin', NOW() - INTERVAL '40 days'),
('lisa_m', '$2b$12$dummy_hash_lisa', NOW() - INTERVAL '35 days'),
('mike_dev', '$2b$12$dummy_hash_mike', NOW() - INTERVAL '30 days'),
('natalie_p', '$2b$12$dummy_hash_natalie', NOW() - INTERVAL '20 days'),
('oliver22', '$2b$12$dummy_hash_oliver', NOW() - INTERVAL '10 days');


-- ==========================================
-- 2. TOPICS
-- ==========================================

INSERT INTO topic
(moderatorID, name, description, createdAt, deletedAt)
VALUES
(1, 'Programming',
 'Discuss programming languages, algorithms, and software development.',
 NOW() - INTERVAL '80 days', NULL),

(4, 'Technology',
 'Talk about technology trends, gadgets, and innovations.',
 NOW() - INTERVAL '75 days', NULL),

(6, 'Gaming',
 'Share gaming experiences, recommendations, and discussions.',
 NOW() - INTERVAL '70 days', NULL),

(7, 'Web Development',
 'Discuss frontend, backend, databases, and web technologies.',
 NOW() - INTERVAL '60 days', NULL),

(10, 'Design',
 'A community for UI/UX, graphic design, and creative work.',
 NOW() - INTERVAL '50 days', NULL),

(2, 'General Discussion',
 'A place for casual conversations and miscellaneous topics.',
 NOW() - INTERVAL '40 days', NULL);


-- ==========================================
-- 3. POSTS
-- ==========================================

INSERT INTO post
(topicID, authorID, title, body, createdAt, updated, deletedAt)
VALUES
(1, 1, 'What programming language should I learn first?',
 'I am new to programming. Which language would you recommend for beginners?',
 NOW() - INTERVAL '20 days', FALSE, NULL),

(1, 2, 'Python vs JavaScript',
 'Which language do you think is more useful to learn in 2026?',
 NOW() - INTERVAL '18 days', TRUE, NULL),

(1, 3, 'Tips for writing clean code',
 'What are your best practices for writing maintainable code?',
 NOW() - INTERVAL '15 days', FALSE, NULL),

(1, 4, 'Understanding recursion',
 'Can someone explain recursion with a simple example?',
 NOW() - INTERVAL '12 days', FALSE, NULL),

(2, 5, 'What technology are you excited about?',
 'There have been so many interesting developments recently. What excites you?',
 NOW() - INTERVAL '19 days', FALSE, NULL),

(2, 9, 'Is AI changing software development?',
 'How has AI affected your daily programming workflow?',
 NOW() - INTERVAL '10 days', TRUE, NULL),

(2, 11, 'Best laptop for developers',
 'Looking for a reliable laptop for software development. Any suggestions?',
 NOW() - INTERVAL '8 days', FALSE, NULL),

(3, 6, 'What games are you playing lately?',
 'Looking for some new games to play during weekends.',
 NOW() - INTERVAL '17 days', FALSE, NULL),

(3, 8, 'Favourite open-world games',
 'What is your favourite open-world game and why?',
 NOW() - INTERVAL '14 days', FALSE, NULL),

(3, 12, 'PC gaming or console gaming?',
 'Which platform do you prefer and what are the reasons?',
 NOW() - INTERVAL '7 days', FALSE, NULL),

(4, 7, 'React or Vue for beginners?',
 'I want to learn a frontend framework. Which one should I start with?',
 NOW() - INTERVAL '16 days', FALSE, NULL),

(4, 13, 'Learning PostgreSQL',
 'What resources would you recommend for learning PostgreSQL?',
 NOW() - INTERVAL '11 days', FALSE, NULL),

(4, 1, 'How do you structure your backend projects?',
 'I am interested in learning about scalable backend project structures.',
 NOW() - INTERVAL '6 days', TRUE, NULL),

(5, 10, 'Share your favourite UI designs',
 'What websites have inspired your approach to UI design?',
 NOW() - INTERVAL '13 days', FALSE, NULL),

(5, 6, 'Dark mode or light mode?',
 'Which theme do you prefer when using applications?',
 NOW() - INTERVAL '9 days', FALSE, NULL),

(6, 14, 'What are your goals this year?',
 'Share something you are hoping to achieve this year.',
 NOW() - INTERVAL '5 days', FALSE, NULL),

(6, 15, 'Favourite productivity habits',
 'What habits help you stay productive throughout the day?',
 NOW() - INTERVAL '3 days', FALSE, NULL),

(1, 9, 'Why is debugging so difficult?',
 'Sometimes finding a tiny bug takes hours. How do you approach debugging?',
 NOW() - INTERVAL '2 days', FALSE, NULL),

(2, 3, 'The future of open-source software',
 'Do you think open-source software will continue growing?',
 NOW() - INTERVAL '1 day', FALSE, NULL),

(3, 5, 'My old gaming setup',
 'I recently upgraded my gaming setup and wanted to share my experience.',
 NOW() - INTERVAL '4 days', TRUE, NOW() - INTERVAL '1 day');


-- ==========================================
-- 4. COMMENTS
-- ==========================================

-- Parent comments first, followed by replies.

INSERT INTO comment
(postID, authorID, parentID, body, createdAt, updated, deletedAt)
VALUES
(1, 2, NULL, 'I would recommend Python. It has a beginner-friendly syntax.',
 NOW() - INTERVAL '19 days', FALSE, NULL),

(1, 3, NULL, 'JavaScript is also a great choice, especially for web development.',
 NOW() - INTERVAL '19 days', FALSE, NULL),

(1, 1, 1, 'Thanks! I think I will give Python a try.',
 NOW() - INTERVAL '18 days', FALSE, NULL),

(1, 4, 1, 'Agreed. Python has a lot of learning resources.',
 NOW() - INTERVAL '18 days', FALSE, NULL),

(2, 5, NULL, 'Both are useful, but it depends on what you want to build.',
 NOW() - INTERVAL '17 days', FALSE, NULL),

(2, 7, NULL, 'I personally prefer JavaScript because I work mostly on websites.',
 NOW() - INTERVAL '16 days', FALSE, NULL),

(2, 2, 5, 'That makes sense. I am interested in backend development too.',
 NOW() - INTERVAL '16 days', TRUE, NULL),

(3, 8, NULL, 'Always use meaningful variable and function names.',
 NOW() - INTERVAL '14 days', FALSE, NULL),

(3, 11, NULL, 'Keep functions small and avoid unnecessary complexity.',
 NOW() - INTERVAL '13 days', FALSE, NULL),

(3, 1, 8, 'Naming things is surprisingly difficult!',
 NOW() - INTERVAL '13 days', FALSE, NULL),

(4, 2, NULL, 'A function calling itself is the basic idea behind recursion.',
 NOW() - INTERVAL '11 days', FALSE, NULL),

(4, 3, 11, 'The factorial example helped me understand this concept.',
 NOW() - INTERVAL '10 days', FALSE, NULL),

(5, 9, NULL, 'Artificial intelligence is probably the most exciting area for me.',
 NOW() - INTERVAL '18 days', FALSE, NULL),

(5, 10, NULL, 'I am more interested in advancements in robotics.',
 NOW() - INTERVAL '17 days', FALSE, NULL),

(6, 1, NULL, 'AI coding assistants have definitely improved my workflow.',
 NOW() - INTERVAL '9 days', FALSE, NULL),

(6, 4, NULL, 'They are useful, but I still review all generated code.',
 NOW() - INTERVAL '8 days', FALSE, NULL),

(6, 9, 15, 'Same here. They are tools rather than replacements.',
 NOW() - INTERVAL '8 days', FALSE, NULL),

(8, 10, NULL, 'Recently I have been playing a lot of indie games.',
 NOW() - INTERVAL '16 days', FALSE, NULL),

(8, 12, NULL, 'I usually play multiplayer games with friends.',
 NOW() - INTERVAL '15 days', FALSE, NULL),

(9, 6, NULL, 'Exploration is what makes open-world games enjoyable.',
 NOW() - INTERVAL '13 days', FALSE, NULL),

(9, 8, 20, 'Exactly! A good story makes it even better.',
 NOW() - INTERVAL '12 days', FALSE, NULL),

(10, 11, NULL, 'PC gaming offers more flexibility in my opinion.',
 NOW() - INTERVAL '6 days', FALSE, NULL),

(10, 12, NULL, 'I prefer consoles because they are convenient.',
 NOW() - INTERVAL '5 days', FALSE, NULL),

(11, 13, NULL, 'React has a larger ecosystem, so I would start there.',
 NOW() - INTERVAL '15 days', FALSE, NULL),

(11, 7, NULL, 'Vue has a gentle learning curve though.',
 NOW() - INTERVAL '14 days', FALSE, NULL),

(12, 1, NULL, 'The official PostgreSQL documentation is a great resource.',
 NOW() - INTERVAL '10 days', FALSE, NULL),

(12, 13, 26, 'I agree. The SQL tutorial is particularly useful.',
 NOW() - INTERVAL '9 days', FALSE, NULL),

(14, 6, NULL, 'I really like minimal and clean interface designs.',
 NOW() - INTERVAL '12 days', FALSE, NULL),

(15, 10, NULL, 'Dark mode, especially when working at night.',
 NOW() - INTERVAL '8 days', FALSE, NULL),

(16, 15, NULL, 'I want to improve my programming skills this year.',
 NOW() - INTERVAL '4 days', FALSE, NULL),

(17, 14, NULL, 'Planning my day the night before helps a lot.',
 NOW() - INTERVAL '2 days', TRUE, NULL),

(18, 5, NULL, 'I usually reproduce the issue and isolate the problem.',
 NOW() - INTERVAL '1 day', FALSE, NULL),

(18, 9, 32, 'Breaking the problem into smaller parts is helpful.',
 NOW() - INTERVAL '1 day', FALSE, NULL),

(19, 2, NULL, 'Open source has made learning development much easier.',
 NOW() - INTERVAL '12 hours', FALSE, NULL);


-- ==========================================
-- 5. POST VOTES
-- ==========================================

INSERT INTO post_vote (postID, userID, value) VALUES
(1, 2, TRUE),
(1, 3, TRUE),
(1, 4, TRUE),
(1, 5, FALSE),
(2, 1, TRUE),
(2, 3, TRUE),
(2, 6, FALSE),
(3, 1, TRUE),
(3, 5, TRUE),
(3, 8, TRUE),
(4, 2, TRUE),
(4, 7, FALSE),
(5, 1, TRUE),
(5, 4, TRUE),
(5, 9, TRUE),
(6, 2, TRUE),
(6, 3, TRUE),
(6, 10, TRUE),
(7, 5, FALSE),
(7, 8, TRUE),
(8, 1, TRUE),
(8, 3, TRUE),
(8, 6, TRUE),
(9, 4, TRUE),
(9, 10, TRUE),
(10, 2, FALSE),
(10, 5, TRUE),
(11, 1, TRUE),
(11, 9, TRUE),
(12, 3, TRUE),
(12, 7, TRUE),
(13, 4, TRUE),
(13, 8, FALSE),
(14, 6, TRUE),
(14, 10, TRUE),
(15, 1, TRUE),
(15, 5, FALSE),
(16, 2, TRUE),
(16, 9, TRUE),
(17, 3, TRUE),
(17, 11, TRUE),
(18, 1, TRUE),
(18, 6, TRUE),
(19, 4, TRUE);


-- ==========================================
-- 6. COMMENT VOTES
-- ==========================================

INSERT INTO comment_vote (commentID, userID, value) VALUES
(1, 1, TRUE),
(1, 3, TRUE),
(1, 4, TRUE),
(2, 5, TRUE),
(2, 6, FALSE),
(3, 2, TRUE),
(4, 1, TRUE),
(5, 1, TRUE),
(5, 4, TRUE),
(6, 2, TRUE),
(7, 3, TRUE),
(8, 1, TRUE),
(8, 5, TRUE),
(9, 2, TRUE),
(10, 4, TRUE),
(11, 1, TRUE),
(11, 5, TRUE),
(12, 3, TRUE),
(13, 2, TRUE),
(13, 4, TRUE),
(14, 1, FALSE),
(15, 2, TRUE),
(15, 5, TRUE),
(16, 3, TRUE),
(17, 1, TRUE),
(18, 2, TRUE),
(19, 3, TRUE),
(20, 4, TRUE),
(21, 6, TRUE),
(22, 1, TRUE),
(23, 2, TRUE),
(24, 5, TRUE),
(25, 3, TRUE),
(26, 4, TRUE),
(28, 1, TRUE),
(29, 6, TRUE),
(30, 2, TRUE);


-- ==========================================
-- 7. AUTH SESSIONS
-- ==========================================

INSERT INTO auth_session
(jwt, userID, createdAt, expiredAt, revokedAt)
VALUES
('11111111-1111-4111-8111-111111111111', 1,
 NOW() - INTERVAL '2 days', NOW() + INTERVAL '5 days', NULL),

('22222222-2222-4222-8222-222222222222', 2,
 NOW() - INTERVAL '1 day', NOW() + INTERVAL '6 days', NULL),

('33333333-3333-4333-8333-333333333333', 3,
 NOW() - INTERVAL '3 days', NOW() + INTERVAL '4 days', NULL),

('44444444-4444-4444-8444-444444444444', 4,
 NOW() - INTERVAL '10 days', NOW() - INTERVAL '3 days', NULL),

('55555555-5555-4555-8555-555555555555', 5,
 NOW() - INTERVAL '1 day', NOW() + INTERVAL '6 days',
 NOW() - INTERVAL '12 hours'),

('66666666-6666-4666-8666-666666666666', 6,
 NOW() - INTERVAL '5 hours', NOW() + INTERVAL '7 days', NULL),

('77777777-7777-4777-8777-777777777777', 7,
 NOW() - INTERVAL '2 hours', NOW() + INTERVAL '7 days', NULL),

('88888888-8888-4888-8888-888888888888', 8,
 NOW() - INTERVAL '1 day', NOW() + INTERVAL '6 days', NULL),

('99999999-9999-4999-8999-999999999999', 9,
 NOW() - INTERVAL '4 days', NOW() + INTERVAL '3 days', NULL),

('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa', 10,
 NOW() - INTERVAL '6 hours', NOW() + INTERVAL '7 days', NULL);