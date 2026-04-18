CREATE TABLE results (
   id SERIAL PRIMARY KEY,
   user_id INT NOT NULL,
   quiz_id INT NOT NULL,
   score INT NOT NULL,
   CONSTRAINT fk_user
   FOREIGN KEY (user_id)
   REFERENCES users(id)
   ON DELETE CASCADE,
   CONSTRAINT fk_result_quiz
   FOREIGN KEY (quiz_id)
   REFERENCES quizzes(id)
   ON DELETE CASCADE
);