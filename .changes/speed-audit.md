### Added
- Every response has a `Server-Timing` header. It shows whether the
  server started cold and how long its S3 and DynamoDB calls took

### Changed
- The [docs](https://openkata.dev/docs/reference/tessl/) name tessl's
  current review commands, `tessl review run` and `tessl review fix`, in
  place of `tessl skill review`
- Pages paint sooner: the site serves its own fonts, so a page no longer
  waits on Google Fonts before it shows anything
- Pages download faster: the server compresses HTML with gzip, which
  makes the skills page about a quarter of its size
