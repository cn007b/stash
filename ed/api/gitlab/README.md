GitLab
-
<br>GitLab Enterprise Edition v16.4.1-ee (few codereviewers).
<br>GitLab Community Edition v16.4.1.

[status](https://status.gitlab.com/)

* Hosted GitLab.
* Self-managed GitLab.

````sh
GITLAB_TOKEN==''
a="Private-Token: $GITLAB_TOKEN"

# list groups
curl -H $a "https://gitlab.com/api/v4/groups"

# list projects
curl -H $a "https://gitlab.com/api/v4/projects"

# list all projects
i=0;
while [ $i -ne 100 ]; do;
  i=$(($i+1)); echo "$i";
  curl -H $a "https://gitlab.com/api/v4/projects?per_page=100&page=$i" >> /tmp/x.json
  echo "," >> /tmp/x.json
done

````

````sh
glab auth status
````
