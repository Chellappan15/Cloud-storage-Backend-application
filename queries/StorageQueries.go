package queries

func FileUploadQuery() string {
	return "INSERT INTO UPLOADED_DATA (file_name, uploaded_by, file_location, file_type, file_size, signedURLForDownload) VALUES(?, ?, ?, ?, ?, ?)"
}

func FileAccessQuery() string {
	return `INSERT INTO FILE_ACCESS
		SELECT owner.id, recipient.id, f.id
		FROM UPLOADED_DATA AS f
		JOIN users AS owner ON owner.id = f.uploaded_by
		JOIN users AS recipient ON recipient.email = ? AND recipient.id <> owner.id
		WHERE owner.email = ? AND f.id = ?`
}

func FolderPresentCheckQuery() string {
	return "SELECT f.id FROM FOLDERS f JOIN users u ON f.created_by = u.id WHERE u.email = ? AND f.folder_name = ?"
}

func FolderCreationQuery() string {
	return "INSERT INTO FOLDERS(folder_name, created_by) VALUES (?, ?)"
}

func UserFiles() string {
	return "SELECT id, uploaded_date, file_name, file_location, file_type, file_size FROM UPLOADED_DATA WHERE uploaded_by = ?"
}

func UserFolders() string {
	return "SELECT id, folder_name FROM FOLDERS WHERE created_by = ?"
}

func CheckFileExist() string {
	return "SELECT f.id, f.file_name, f.file_location FROM UPLOADED_DATA AS f WHERE f.uploaded_by = ? and f.id = ?"
}

func OwnedFileForDownload() string {
	return `SELECT f.file_name, f.file_location
		FROM UPLOADED_DATA AS f
		JOIN users AS owner ON f.uploaded_by = owner.id
		WHERE owner.email = ? AND f.id = ?`
}

func CheckFileExistUsingFilePath() string {
	return "SELECT f.id, f.file_name, f.file_location FROM UPLOADED_DATA AS f WHERE f.uploaded_by = ? and f.file_location = ?"
}

func RemoveFileEntry() string {
	return "DELETE FROM UPLOADED_DATA WHERE id = ? AND uploaded_by = ?"
}

func AddToCleanup() string {
	return "INSERT INTO clean_up (user_id, object_key) VALUES (? , ?)"
}
