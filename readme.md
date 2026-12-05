####go virus file checker based on opswat api




```sql
CREATE TABLE public.filecheckinfo (
  "uuid" varchar(36) primary key ,
  user_id varchar NULL,
  md5 varchar NULL,
  opswat_file_id varchar NULL,
  file_name varchar NULL,
  dt_ timestamp NULL,
  "result" varchar NULL,
  is_blocked bool NULL,
  scan_result jsonb NULL
);
```

#### Docker
- Edit app.properties and set your db configuration
- Have the dbhost be available to the docker env host 

```
$docker build --tag filechecker .
$docker images
```
see the last docker images built with name `filechecker`
```
$docker run -p 8080:8080 <image_id>
e.g.
$docker run -p 8080:8080 7e0c6dc681b5
````
#### USAGE

Pass the configuration file path using any of these forms:

```sh
go run ./src ./app.properties
go run ./src --config ./app.properties
go run ./src -c ./app.properties
```

With no arguments, the application uses `/conf/app.properties`.

 upload file:
````
curl -X POST http://localhost:8080/file -F "myFile=@eicar.com" -Fuser=your_user_id_here
````
response:
```
{"requestId":"633dd3bd-1cf2-40ff-8f3c-88abf614bb44"}
```
get status:
```
curl  http://localhost:8080/file/633dd3bd-1cf2-40ff-8f3c-88abf614bb44
```


##### opswat upload sample

```	
curl --post \
--url 'https://api.metadefender.com/v4/file' \
	 --header 'apikey: ' \
 --header 'filename: Hello_World.txt' \
 --header 'archivepwd: Welcome123' \
 --header 'filepassword: Welcome123!@#' \
 --header 'samplesharing: 1' \
 --header 'privateprocessing: {privateprocessing}' \
 --header 'downloadfrom: https://code.visualstudio.com/docs/?dv=win' \
 --header 'rule: sanitize' \
 --header 'sandbox: windows10' \
 --header 'sandbox_timeout: long' \
 --header 'sandbox_browser: long' \
 --header 'callbackurl: https://webhook.site/' \
 --header 'metadata: [object Object]' \
 
Allowed values for rule:
- multiscan (performs multiscanning)
- sanitize (performs both multiscanning and file sanitization)
- cdr (file sanitization without multiscan)
- unarchive (performs both unarchiving and multiscanning)
- dlp (performs data loss prevention)
```
	


### opswat key limits
```
 https://www.opswat.com/docs/mdcloud/metadefender-cloud-api-v4#getapikey-remaining-limits


 curl --get \
 --url 'https://api.metadefender.com/v4/apikey/limits/status' \
 --header 'apikey: '
```

