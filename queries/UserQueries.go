package queries

func UserAdd() string {
	return "INSERT INTO users (name, email, password) VALUES (?, ?, ?)"
}

func UserFind() string {
	return "SELECT id, password FROM users WHERE email = ?"
}

func BulkUserFindQuery() string {
	return "SELECT id FROM USERS WHERE email in (?, ?)"
}

func DeleteUser() string {
	return "DELETE FROM Users WHERE id = ?"
}

func UserDetailFind() string {
	return "SELECT name, email, id FROM users where email = ?"
}
