### Fixed
- Skill, rule and profile names on artifact pages link to their pages
  again on the live site
- A link to a version that does not exist, such as
  `/skills/grill-me/9.9.9`, shows "not found" instead of an empty page
- An MCP install returns an error instead of an incomplete artifact when
  a file cannot be read, and installs every file of a large artifact
- The MCP server tries again to read the list of artifacts when it could
  not read it at start-up
- Changelog entries that start with a letter such as "é" or an emoji
  show it whole instead of as broken characters
- The MCP list tools return an empty list instead of `null` when no
  artifact has the tag asked for
- The [skills list](https://openkata.dev/skills/) shows benchmark models
  in the same order on every load, and a tie for the best score always
  names the same model
- Paths below the catalog and getting-started pages, such as
  `/catalog/x`, show "not found" instead of the page
- An artifact name is linked in a paragraph even when the same name
  first appears there inside a longer word
