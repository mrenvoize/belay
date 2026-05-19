# Nice to have

- Improved Telegram flow - DONE
- Fix dates and times not getting populated by the enquiry on each activity slot - DONE
- Add a record of when an enquiry was placed and display it on the enquiry management page - DONE
- Add 'Activities' column to the 'Enquiries' admin home page for quick view of requests - DONE
- Add list of active polls in the /instructor pages and allow instructors to update their responses (Unavailable -> Maybe|Available, Maybe -> Available, but not Available to another state.. that should require contacting the admin) - DONE
  - Can we add detail around who else has been polled and what their replies have been to that display too? - DONE
- Move content of 'My Qualifications' under 'My Profile' in /instructors views - DONE
- If an instructor changes their preferred notification type, we should re-poll/chase them with any outstanding active polls - DONE
- Make the WebUI Mobile First - DONE
- An instructor should be able update their poll response from /instructor even if they've not yet replied via the poll link - DONE
- It would be helpful to have a 'section' select on the enquiry with 'Squirrels', 'Beavers', 'Cubs', 'Scouts', 'Explorers', 'Network' and 'Other' as the options (This lets the instructors know the age group) - DONE
- In our bookings slots, the end time should always be after the start time, our datetime picker currently allows any datetime to be selected.. it would be good to default to 1.5h after the start time - DONE
- Compare our form to <https://forms.office.com/pages/responsepage.aspx?id=flLErQPpHESib_SUiVDXQYnJUwBslEtCmG0bwtfVB6xURElGVzgxN0JFWDVDRUVQVjg4QVNLUEhROS4u&route=shorturl>
  - We should have options to cover the various uses in that form
- Also look at <https://stevenagescouting.org.uk/about/our-places/canyon/> for comparison of how the existing site looks
- The current system has a public calendar: <https://teamup.com/ks2r9oo2m4kzmsw9fe?view=m&tz=Calendar%20default&showProfileAndInfo=0&showSidepanel=1&showViewHeader=1&showAgendaDetails=0&showDateControls=1&showDateRange=1>, we should replicate this somehow and it would be good to expose some level of this in the bookings form so enquiries can get feedback of double bookings early in the process
  - Public iCal feed of confirmed bookings (activity + site + time, no group names) available at GET /api/calendar/public.ics - DONE
- Properly link sites to activities and instructors
