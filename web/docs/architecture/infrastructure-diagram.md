---
title: Infrastructure diagram
description: The AWS infrastructure behind openkata.dev and the MCP server.
order: 2
---

# Infrastructure Diagram

![Users reach CloudFront from a browser or an MCP client. CloudFront
sends /mcp to the openkata-mcp Lambda and the rest to the
openkata-web Lambda. Both read the S3 bucket and write the DynamoDB
tables.](infrastructure-diagram/infrastructure.svg)

## Flow

- **Web user** → `openkata.dev` → CloudFront → Lambda `openkata-web`
  → reads S3, writes DynamoDB
- **MCP client** → `openkata.dev/mcp` → CloudFront → Lambda
  `openkata-mcp` → reads S3, writes DynamoDB
- Both Lambdas share the same S3 bucket and DynamoDB tables

## Services

| Service | Resource | Purpose |
|---------|----------|---------|
| S3 | `openkata-artifacts` | Skill/rule/profile files, versions.json |
| DynamoDB | `openkata-downloads` | Per-artifact download counters |
| DynamoDB | `openkata-download-events` | Per-download event log (analytics) |
| Lambda | `openkata-web` | Website serving |
| Lambda | `openkata-mcp` | MCP server for agent clients (nine tools) |
| CloudFront | distribution | HTTPS, viewer country; routes `/mcp*` to MCP |
| Route 53 | `openkata.dev` | DNS |
| ACM | certificate | TLS for openkata.dev |

## Notes

- CloudFront fronts both Lambdas. The distribution has the web
  Lambda's Function URL as its default origin and the MCP Lambda's
  Function URL as a second origin for `/mcp*`
  (`infra/add-mcp-to-cloudfront.sh`)
- CloudFront adds the `CloudFront-Viewer-Country` header. Only the
  web server reads it, for archive downloads. The MCP server
  records an empty country for every install
- Both Lambdas run in `eu-north-1` (Stockholm), arm64, 128MB
