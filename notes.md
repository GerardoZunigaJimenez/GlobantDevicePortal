# NOTES

## How I Worked & Used AI
I am a Go backend dev, so my main skill is backend and architecture. Because we had little time, I used AI from the start to move faster. I reviewed the code, said what was wrong, and changed things on the go. This helped a lot on the frontend, where I picked **Vite + Vanilla TypeScript** because it is simple and fast.

## What Was Done
1. **Plan:** I read all the requirements first and made a plan. I knew frontend was the hard part for me.
2. **Backend start:** I set up Git, the project folders, `main.go`, and `config`.
3. **Data and tests:** I connected `main.go` and made the `internal` folders (`entities`, storage, and seed loader). I asked for tests, checked them, and fixed things.
4. **Calendar and rules:** I worked on the month grid with AI. I added an option to start the week on Sunday or Monday. I made `calendar` and `compliance` folders with tests and fixed the tests after checking the output.
5. **Service and routes:** I moved the logic to `service` and made `contracts` for the HTTP response. I prepared the path for participants and changed the URL routes from static to more flexible.
6. **End-to-end tests and CORS:** I tested with the example from the README. The response was different and we had a CORS error with Vite. I added middleware to fix it for local dev.
7. **Makefile checks:** I tested the backend again and added `check-go` and `check-fe` in the `Makefile` to make sure Go and frontend tools are ready before running.
8. **Frontend setup:** I created the frontend with **Vite + Vanilla TypeScript** (`vanilla-ts`), added the `/api` proxy to `http://localhost:8080` in `vite.config.ts`, and checked that `fetch` works from the browser.
   Ccurrently I'm on this step, generating the frontend. XD!!!

## NOTE: Work Plan is the PDF added to the repo, at root folder
[GlobantDevicePortal_WorkPlan_Update.pdf](./GlobantDevicePortal_WorkPlan_Update.pdf)


