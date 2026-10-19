title: tm_receive_image
status: exploring 

problem: 
  Receive POST requests from REST call, validate that request and persist them to parquet files in S3
  Transaction history persisted to AuditLogger
  Metrics published using Cloud Watch
  Planing only. No implementation in this file.

constraints
 - team: small, prefers managed services, prefers go, deploments with teraform

functions:
  post-tm_image:
    in: 
services:
  AuditLogger
  provided library
  fits: log-record 

## Post image tm schema
ImageTM: object
  
## Event record schema

EventRecord: object
  id: string
  timestamp: string
  # Map of string, string pairs to hold arbitrary data
  additional?: {string}