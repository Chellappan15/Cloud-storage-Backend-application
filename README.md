# Cloud Storage API

Go REST API for the [Cloud Storage Expo app](https://github.com/Chellappan15/cloud-Storage). MySQL owns user and file metadata. Firebase Storage holds file contents under generated object keys scoped to the uploader.

## File lifecycle

1. **Upload.** The API verifies the JWT, accepts a multipart file up to 10 MiB, and writes the contents to Firebase Storage. It then saves ownership and metadata in MySQL. If the metadata write fails, the API checks whether it committed, attempts safe cleanup for definite failures, and records unresolved objects for cleanup.
2. **Download.** The API looks up the file by both ID and authenticated owner. It signs a fresh Firebase URL valid for five minutes. The client downloads directly from storage.
3. **Delete.** The API verifies ownership before removing the storage object and its MySQL record. If the object is already gone, it can still remove the metadata.

Passwords are hashed with bcrypt. Signed download URLs can be used by anyone who receives them until they expire. The cleanup table records work for later reconciliation. No cleanup process runs in this repository.

## Run locally

Requirements are Go 1.26.4 or newer, MySQL 8, and a Firebase Storage bucket. The bucket credentials need object create/delete permissions and a signing identity for downloads.

1. Create a MySQL database named `cloud_storage` and grant the application user access. Import [database/schema.sql](database/schema.sql) into it. For example, run `mysql -u cloud_storage_app -p -D cloud_storage` and then `SOURCE database/schema.sql;` in the MySQL shell.
2. Copy [`.env.example`](.env.example) to `.env`. Set `DBUSER`, `DBPASS`, a random `JWT_SIGNING_STRING`, and `FIREBASE_STORAGE_BUCKET` (bucket name without `gs://`). Point `GOOGLE_APPLICATION_CREDENTIALS` to a local service account credential file outside the repository. If using Expo web, set `WEB_ORIGIN` to the browser's exact origin.
3. Run `go run .`. The API listens on `http://localhost:8085`. `GET /healthz` returns `204` once the server has started.

[Google Cloud authentication documentation](https://docs.cloud.google.com/storage/docs/authentication)

## API reference

| Method and path | Request |
| --- | --- |
| `POST /user/adduser` | JSON with `username`, `email`, and `password` |
| `POST /user/loginuser` | JSON with `email` and `password` |
| `GET /user/files` | List the current user’s files and folder records |
| `POST /user/fileupload` | Multipart form field named `file` |
| `GET /user/files/{id}/download` | Return the owner a five-minute URL in `data.url` |
| `POST /user/deletefile` | JSON with `file_id` |
| `POST /user/addfolder` | JSON with `foldername` |

Use the `data.token` from signup or login in the `auth-token` header for file and folder requests. Folder records are separate from uploaded files. The existing access-grant endpoint records shares, and the download endpoint currently serves owners only.

## Verify file ownership

Run `go test ./...` for the automated checks. To verify the full flow against a development database and bucket, create two test accounts, upload a small file with the first account, and take its `id` from `GET /user/files`. Make the following requests with each account’s token:

```sh
curl -i -H "auth-token: OWNER_TOKEN" http://localhost:8085/user/files/FILE_ID/download
curl -i -H "auth-token: OTHER_TOKEN" http://localhost:8085/user/files/FILE_ID/download
```

The owner should receive `200` with a signed URL and `Cache-Control: no-store`. The other account should receive `404`, the same status as for a missing file. A request without a token should receive `401`. Open the owner's link, compare the file to the original, and delete the test file through the app.
