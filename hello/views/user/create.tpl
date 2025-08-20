{{ template "base.tpl" . }}

{{ define "content" }}
  <h1>User - Create</h1>
    {{if .has_error}}
    <div class="alert alert-danger" role="alert">
    Error: {{.error}}
    </div>
    {{end}}
  <form action="" method="POST">
    {{ .xsrfdata }}
    
    <div class="form-group">
      <label for="name">Name</label>
      <input type="text" class="form-control" id="name" name="name" placeholder="Your name">
    </div>
    <div class="form-group">
      <label for="gender">Gender</label>
      <input type="text" class="form-control" id="gender" name="gender" placeholder="Gender">
    </div>
    <div class="form-group">
      <label for="birthday">Birthday</label>
      <input type="date" class="form-control" id="birthday" name="birthday" placeholder="Birthday">
    </div>
    <button type="submit" class="btn btn-primary">Submit</button>
  </form>
{{ end }}
