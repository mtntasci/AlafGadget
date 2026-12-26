def find_user(conn, user_id)
  conn.exec("SELECT * FROM users WHERE id = #{user_id}")
end
