# Flinters VN Exam

## Setup Guide
1. Pull the repository
2. Install Go
3. Copy the config.yaml.template to config.yaml
4. Update the config.yaml with the correct input file path

## Run the program
* At the root of project, running this command
    ```
    go run main.go
    ```
* The output files will be in the **output/** folder

## External Libraries
* github.com/spf13/viper: for configuration

## Processing time for the template file:
* Memory usage
    ```
    Showing nodes accounting for 5355.34kB, 100% of 5355.34kB total
    Showing top 10 nodes out of 25
    flat  flat%   sum%        cum   cum%
    2052kB 38.32% 38.32%     2052kB 38.32%  runtime.allocm
    1762.94kB 32.92% 71.24%  1762.94kB 32.92%  runtime/pprof.StartCPUProfile
    516.01kB  9.64% 80.87%   516.01kB  9.64%  runtime/pprof.(*profMap).lookup
    512.31kB  9.57% 90.44%   512.31kB  9.57%  os.newFile
    512.08kB  9.56%   100%   512.08kB  9.56%  compress/gzip.NewWriterLevel
    0     0%   100%  1762.94kB 32.92%  main.main
    0     0%   100%   512.31kB  9.57%  os.NewFile (inline)
    0     0%   100%   512.31kB  9.57%  os.init
    0     0%   100%   512.31kB  9.57%  os.newFileFromNewFile
    0     0%   100%   512.31kB  9.57%  runtime.doInit
    ```

* CPU usage
    ```
    Showing nodes accounting for 5180ms, 72.86% of 7110ms total
    Dropped 64 nodes (cum <= 35.55ms)
    Showing top 10 nodes out of 62
    flat  flat%   sum%        cum   cum%
    1600ms 22.50% 22.50%     4130ms 58.09%  encoding/csv.(*Reader).readRecord
    640ms  9.00% 45.57%      640ms  9.00%  strconv.readFloat
    480ms  6.75% 52.32%      480ms  6.75%  strconv.ParseUint
    360ms  5.06% 57.38%      360ms  5.06%  runtime.cgocall
    320ms  4.50% 61.88%      800ms 11.25%  strconv.ParseInt
    220ms  3.09% 64.98%      220ms  3.09%  aeshashbody
    200ms  2.81% 67.79%      720ms 10.13%  runtime.mapaccess2_faststr
    190ms  2.67% 70.46%     6900ms 97.05%  flinters-vn-exam/app/services.fetchDataByCampaignIDFromFile
    170ms  2.39% 72.86%     1290ms 18.14%  bytes.IndexByte (inline)

    ```