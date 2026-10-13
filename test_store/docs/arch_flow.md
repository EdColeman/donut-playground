# Generic Receive Dataflow

This is generic dataflow

```mermaid
---
title REST POST dataflow
---
flowchart TD
A[REST] --- xB([IsAuthorized])
xB --- C@{ shape: bucket, label: "bucket"}
```

```mermaid
graph TD
    Rest[Rest API] --> M{Allowed}
    subgraph Allowed
      M -- No --> Drop
    end
    subgraph Authorized
      M -- Yes --> Auth{Authorized}
      Auth -- No --> DLQ(Send to DLQ) 
    end
    subgraph Format
      Auth -- Yes --> F
    end
```
```mermaid
graph TD
    A[Start] --> B{Choice}
    subgraph Authorization
      B -- Yes --> C[Bottom Path]
      B -- No --> D[Right Path]
      D --> F(text)
    end
    C --> E(format)
    E --> G(store)
```

```mermaid
architecture-beta
    group api(cloud)[API]
    service db1(database)[DB1] in api
    service db2(database)[DB2] in api
    service db3(database)[DB3] in api
    service mcp(server)[MCP] in api
    db1:R --> L:mcp
    db2:R --> L:mcp
    db3:R --> L:mcp
    align column db1 db2 db3

```

```mermaid
architecture-beta
    group api(logos:aws-lambda)[API]

    service db(logos:aws-aurora)[Database] in api
    service disk1(logos:aws-glacier)[Storage] in api
    service disk2(logos:aws-s3)[Storage] in api
    service server(logos:aws-ec2)[Server] in api
    service sns(aws:simple-queue-service)[SNS Notification] in api

    db:L -- R:server
    disk1:T -- B:server
    disk2:T -- B:db

```