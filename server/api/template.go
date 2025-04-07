package api

var viewTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>Warnings</title>
</head>
<body>
	<h1>Warnings</h1>
	<table>
		<tr>
			<th>Device Name</th>
			<th>Message</th>
			<th>Filename</th>
			<th>Hash</th>
			<th>Time</th>
		</tr>
		{{range $message := .}}
		<tr>
			<td>{{$message.DeviceName}}</td>
			<td>{{$message.Message}}</td>
			<td>{{$message.Filename}}</td>
			<td>{{$message.Hash}}</td>
			<td>{{$message.Time.Format "2006 01 02 15:04:05"}}</td>
		</tr>
		{{end}}
	</table>

</body>
`