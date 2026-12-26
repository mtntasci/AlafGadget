async function getUserSafe(db, userId) {
  return db.query("SELECT * FROM users WHERE id = $1", [userId]);
}
