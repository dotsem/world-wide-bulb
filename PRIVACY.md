<!--
The privacy statement of the public instance at wwb.dotsem.be, which links here through PRIVACY_URL.
If you run your own instance, you are the controller for it: write your own statement for your
setup (operator, proxy, Turnstile, retention, log rotation), host it anywhere and set PRIVACY_URL.
-->

# Privacy Statement

_Last updated: 15 December 2026_

This statement covers the public World Wide Bulb instance at [wwb.dotsem.be](https://wwb.dotsem.be). World Wide Bulb is open source: anyone who self-hosts it is the controller for their own instance, and this statement does not apply there.

## Who I am

World Wide Bulb is a hobby project run by Sem Van Broekhoven (dotsem), a private individual in Belgium. Contact me at [info@dotsem.be](mailto:info@dotsem.be) for any question or request about your data.

## What I process and why

| Data                                                                    | Purpose                                               | Legal basis                                                              | Kept for                                                      |
| ----------------------------------------------------------------------- | ----------------------------------------------------- | ------------------------------------------------------------------------ | ------------------------------------------------------------- |
| IP address, request time, method, path and response status (server log) | Security, abuse investigation, debugging              | Legitimate interest (Art. 6(1)(f) GDPR)                                  | Until the log rotates out, at most 30 MB of log data          |
| IP address, and a salted hash of your IP address and device ID          | Enforcing rate limits and the toggle cooldown         | Legitimate interest                                                      | In server memory only, never written to disk, gone on restart |
| Country of your connection, as reported by Cloudflare                   | Showing where toggles come from in the public history | Legitimate interest                                                      | As long as the toggle is stored                               |
| Toggle time, new bulb state and the reason you type                     | The public toggle history                             | Legitimate interest; the reason is optional and you choose to publish it | Indefinitely, unless you ask me to delete it                  |

I do not store your IP address, or a hash of it, with your toggles. I do not sell data, run analytics or show ads, and I do not build profiles.

**Reasons are public.** Anything you type as a reason is shown on the site and sent to everyone using the public API, SSE and WebSocket streams. Others may copy it before I can delete it. Do not put personal information in a reason.

## Cookies and local storage

I only use what the site needs to work and to resist abuse. There are no tracking or advertising cookies, so I do not ask for consent.

| Name             | Type          | Purpose                                                                           | Expires            |
| ---------------- | ------------- | --------------------------------------------------------------------------------- | ------------------ |
| `device_id`      | Cookie        | A random, signed ID that tells devices on the same network apart for the cooldown | 1 year             |
| `human`          | Cookie        | Remembers that you passed the Cloudflare Turnstile check                          | 1 hour             |
| `wwb_seen_intro` | Local storage | Remembers that you closed the intro dialog                                        | Until you clear it |

## Third parties

I use [Cloudflare](https://www.cloudflare.com/privacypolicy/) as my processor:

- **Proxy and CDN:** all traffic to the site passes through Cloudflare, which sees your IP address and request data and tells me your country.
- **Turnstile:** before you can toggle, Cloudflare Turnstile checks that you are human. It processes browser and device signals to do this. See the [Turnstile privacy addendum](https://www.cloudflare.com/turnstile-privacy-policy/).

Cloudflare may process data outside the EU. Those transfers are covered by the EU-US Data Privacy Framework and the European Commission's Standard Contractual Clauses.

## Your rights

Under the GDPR you have the right to access, correct or delete your data, to restrict or object to its processing, and to data portability. To delete a reason, email me the time of the toggle and the reason text. I answer within one month.

Because I do not link toggles to IP addresses, I usually cannot find your data from your IP address alone.

If you think I handle your data unlawfully, you can complain to the Belgian Data Protection Authority ([dataprotectionauthority.be](https://www.dataprotectionauthority.be)).

## Changes

I will update this page when what I process changes. The date at the top shows the latest version. Its full history is in the [GitHub repository](https://github.com/dotsem/world-wide-bulb/commits/main/PRIVACY.md).
