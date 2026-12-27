# sounder
A simple application to play custom sounds at random intervals

## Backend
#### Language
<ul>

All Go 

</ul> 

#### structure
<ul>

main.go -> instantiates the services & frontend wails.  
pkg/poller -> Holds the business logic for runtime. Evaluates configuration and determines when sounds should be played or cooldown evoked.  
pkg/sound -> Defines interface for sound to support varying file extensions and encodings without the poller needing explicit logic to handle each file. The meat of the project is here as far as understanding how the OS plays sounds.  

</ul>

## GUI
I will experiment with something called wails 


## Wails
- https://wails.io/quick-start/installation/
- https://wails.io/tutorials/03-notes-vanilla/
