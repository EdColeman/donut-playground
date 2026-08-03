explore AWS architecture with thses functions to create a persistent micro service to validate
without ambiguity that a string has not been seen before.  

# ingest function 
- receive a large csv file from s3 and process 
- the file can contin up to 10 billion unique entries
- csv format
| id - type: string | action - type string |
- file will be either
a) a full file with the all ids and states
b) a partial file with rolling updates. The file will contain overlapping entries with the full file plus new updates since last partial file
- update will be received daily or processed on demand
- generate a parquet file that will be used by other external processing
- generate a file for bulk-loading into a backing store to determine if 

# Lookup function:
- provide a rest endpoint to look up a list of strings to see if they have been seen
- return http code 200:okay if no items have been seen in the list
- return http code 409:conflict and the count and list of item that are on the list

- consider alternatives, include using a cuckoo filter to speed responses
- consider postgres, duckdb and other backend for cuckoo filter "maybe" responses

