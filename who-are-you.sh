
# Fetch the superhero data and parse it with jq to get the name for ID 70
curl -s "https://learn.zone01kisumu.ke/assets/superhero/all.json" | jq '.[] | select(.id == 70) | .name'