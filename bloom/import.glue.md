How to run

--input_path s3://my-ingest-bucket/incoming/2026-08-02/full.csv
--output_parquet_path s3://my-datalake/state/current/
--output_dynamodb_path s3://my-dynamodb-import/2026-08-02/
--is_full_load true
--previous_state_path s3://my-datalake/state/previous/   # only for partial

Recommended Glue settings for 10 B scale:

Worker type: G.2X or G.4X (memory-optimized)
Number of workers: start with 50–100 and scale based on job duration
Glue version: 4.0 or 5.0
Job timeout: several hours

After the job finishes

Run the DynamoDB ImportTable API pointing at s3://my-dynamodb-import/2026-08-02/
Once the import succeeds, update your lookup service to the new table name
Rebuild / hot-swap the Cuckoo or Bloom filter from the new state

This snippet gives you the three critical optimizations AWS recommends:

Explicit randomization
Multiple mid-sized files
Compression

optimized shuffle

# After you have df_state ready

TARGET_ROWS_PER_FILE = 4_000_000
num_files = max(50, min(15000, int(df_state.count() / TARGET_ROWS_PER_FILE)))

df_for_dynamo = (
    df_state
    .withColumn("salt", F.xxhash64(F.col("id")) % 2048)   # higher modulus = better spread
    .repartition(num_files, "salt")
    .drop("salt")
    .withColumn("r", F.rand())
    .sortWithinPartitions("r")
    .drop("r")
    .select("id")                    # only what DynamoDB needs
)

# Write compressed multi-file output
df_for_dynamo.write \
    .mode("overwrite") \
    .option("compression", "gzip") \
    .option("header", "false") \
    .csv(args['output_dynamodb_path'])

spark.conf.set("spark.sql.shuffle.partitions", num_files * 2)   # or 2–4× number of cores
spark.conf.set("spark.sql.adaptive.enabled", "true")
spark.conf.set("spark.sql.adaptive.coalescePartitions.enabled", "true")
spark.conf.set("spark.sql.adaptive.skewJoin.enabled", "true")
spark.conf.set("spark.shuffle.compress", "true")
spark.conf.set("spark.shuffle.spill.compress", "true")

