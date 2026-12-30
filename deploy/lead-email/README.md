# Turning on email to leads

The code is complete (`services/crm-core/email.go`); what is missing is an Amazon SES account for it to send through. Sign-in codes and
invitations are not affected: they go through the notifications service and its own mail server.

**Never send lead email through that mail server.** One complaint too many and sign-in codes stop arriving for everyone.

[aws.yaml](aws.yaml) makes everything in AWS in one go. It has not been run on a real account yet. By hand, in this order:

1. **AWS → CloudFormation → Create stack**, region **us-east-1**, upload `aws.yaml`, keep the values, tick the box about IAM, create.
2. **Cloudflare → DNS:** add the MX and the three CNAME records from the stack's **Outputs**, the CNAMEs as *DNS only*.
3. **IAM → Users → callerwhale-lead-email → Security credentials → Create access key.** It is shown once: put it straight into Coolify.
4. **Coolify, crm-core and crm-outbox:** the values from the **Settings** output, `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`. Restart both.
5. **SES → Email receiving → callerwhale-replies → Set as active.** The template cannot do this one.
6. **SNS → Subscriptions →** the one ending in `/email/inbound` **→ Request confirmation.** crm-core confirms it by itself, and the status turns to
   Confirmed. It could not before step 4, as it takes messages only from the topic it was told about.
7. **SES → Account dashboard → Request production access.** Until Amazon says yes (about a day) SES sends only to addresses verified there.

Then each agency adds its own sending domain in the CRM (Settings → Email), which shows the DNS records it needs.

To check: send an email from a lead's page to an address of your own, answer it, and see the answer on the lead. Then send one to
`bounce@simulator.amazonses.com` and see it marked as bounced.

Amazon closes accounts that send email people did not ask for. Say so to agencies before they email a cold list.
