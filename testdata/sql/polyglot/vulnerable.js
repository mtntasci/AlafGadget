async function getUser(db, userId, email) {
  const q1 = `SELECT * FROM users WHERE id = ${userId}`;
  const q2 = "DELETE FROM users WHERE email = '" + email + "'";
  return db.query(q1, q2);
}
