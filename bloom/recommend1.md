S3 (ingest bucket) 
    │ S3 Event / EventBridge / API trigger
    ▼
Step Functions + AWS Glue (Spark)  ←─── primary orchestrator for 10B-scale processing
    │
    ├──► Current-state Parquet (S3 data lake, versioned/partitioned)
    ├──► Bulk-load files (CSV or DynamoDB JSON) for membership store
    └──► Optional: rebuild artifacts for probabilistic filter

DynamoDB (exact membership store)  ←─── source of truth for “seen”
    ▲
    │ BatchGetItem / conditional checks
    │
Lookup service (ECS Fargate or EC2 Auto Scaling)
    │  in-process Cuckoo/Bloom filter (or ElastiCache Valkey Bloom)
    │
API Gateway (or ALB)  ←─── REST endpoint