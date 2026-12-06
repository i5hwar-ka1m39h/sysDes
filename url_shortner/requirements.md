Requirement	Description
Create short URL	Convert a long URL into a short URL
this shit is simple for each long url create a short url with /uuid
uuid is the id simple

Redirect	Redirect short URL to original URL
this shit also simple

Custom alias	Allow users to choose a custom short code
this is slighlty complex becuase i need to search in db if the alias or that special name exist or not

Expiration	Allow URLs to expire
can be simple each should i have a expiration time can be implemented by redis or cron jon

Delete	Allow owners to delete URLs
this is also simple

Analytics	Track clicks, location, device, and time
click is simple (if clickin then visiting server) ti:me is also simple need to thing about other data

User accounts	Allow users to manage their URLs
whats there to manage except the crud

