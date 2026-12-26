def get_users(cursor, user_id, role):
    cursor.execute(f"SELECT * FROM users WHERE id = {user_id}")
    cursor.execute("UPDATE users SET role = '{}' WHERE id = 1".format(role))
    cursor.execute("DELETE FROM users WHERE id = %s" % user_id)
