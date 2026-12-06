# Northfield Mortgage Servicing: loss mitigation workflow specification

## Purpose and product

This specification describes how Northfield's servicing platform handles loss mitigation: receiving and completing applications, reviewing them and sending decisions, holding foreclosure activity while a borrower is under review, running appeals, and carrying files across servicing transfers. Each requirement names the rule it implements.

Northfield is not a small servicer. The investors whose loans it services offer trial and permanent loan modifications, payment forbearance programs and repayment plans. The platform offers no deferral product that postpones repayment until payoff, sale or maturity.

Northfield both acquires servicing by transfer and transfers servicing to other servicers, so the platform supports boarding loans in and sending files out.

The workflow is built from seven services: Intake, which receives and tracks applications; Underwriting, which reviews them; Collections, which handles hardship outreach and short-term plans; Letters, which produces borrower correspondence; the Foreclosure Hold service, which blocks referral, motions and sales; the Appeals desk; and Boarding, which handles transfers.

## Applications and completeness

Any request in which a borrower asks for relief and gives financial information can become an application: an inquiry turns into one once the borrower provides information Underwriting would review, and an application "is considered expansively and includes any" prequalification request. [cfr:comment 41(b)(1)-2]

An application is complete when Northfield "has received all the information that the servicer requires from a borrower" for the options available to that borrower, and Intake must "exercise reasonable diligence in obtaining documents and information" to complete it. [cfr:12 CFR 1024.41(b)(1)]

Intake checklists are set per investor program. Collection for one option may stop once information confirms the borrower is ineligible for it under investor rules, but never "based solely upon the borrower's stated preference", and collection continues for every other available option. [cfr:comment 41(b)(1)-1]

Intake must request missing items "promptly after receiving the loss mitigation application", for example by calling the applicant at once for a missing employer phone number. [cfr:comment 41(b)(1)-4] [cfr:comment 41(b)(1)-4.i]

A file is complete once the borrower has sent everything required from the borrower, even while a third-party item such as a credit report is outstanding: what counts is whether "a borrower has submitted all information required from the borrower". [cfr:comment 41(b)(1)-5]

Where an application comes from a potential successor in interest whose identity and ownership interest are not yet confirmed, Northfield "may, but need not, review and evaluate the loss mitigation application" before confirmation. [cfr:comment 41(b)-1.i]

If review waits for confirmation, Intake must "preserve the loss mitigation application and all documents submitted" with it; on confirmation the file is reviewed under this workflow if the property is the successor's principal residence, and it is treated as received on the confirmation date. [cfr:comment 41(b)-1.ii]

## Acknowledging an application

For an application received "45 days or more before a foreclosure sale", Intake must promptly "review the loss mitigation application to determine if the loss mitigation application is complete". [cfr:12 CFR 1024.41(b)(2)(i)] [cfr:12 CFR 1024.41(b)(2)(i)(A)]

If no sale is scheduled when the application arrives, the platform treats it "as having been received 45 days or more before any foreclosure sale". [cfr:comment 41(b)(2)(i)-1]

Letters sends the acknowledgment letter "within 5 days (excluding legal public holidays, Saturdays, and Sundays) after receiving the loss mitigation application". It says whether the application is complete or incomplete, lists any missing documents with the date to send them, and tells the borrower to "consider contacting servicers of any other mortgage loans secured by the same property". [cfr:12 CFR 1024.41(b)(2)(i)(B)]

After the acknowledgment letter, a gap or error found "in the course of evaluating the loss mitigation application submitted by the borrower" is resolved from the documents on file; Underwriting goes back to the borrower for more documents during review only when the borrower reports a change in circumstances. [cfr:comment 41(b)(2)(i)(B)-1]

The acknowledgment letter must give "a reasonable date by which the borrower should submit the documents and information" needed to complete the application. By default that date is "30 days after the date the servicer provides the written notice". [cfr:12 CFR 1024.41(b)(2)(ii)] [cfr:comment 41(b)(2)(ii)-1]

The date is capped by the next milestone: "the reasonable date must be no later than the earliest of" the date any submitted document goes stale, the 120th day of delinquency, the date 90 days before a scheduled sale, and the date 38 days before it. [cfr:comment 41(b)(2)(ii)-2] [cfr:comment 41(b)(2)(ii)-2.i] [cfr:comment 41(b)(2)(ii)-2.ii] [cfr:comment 41(b)(2)(ii)-2.iii] [cfr:comment 41(b)(2)(ii)-2.iv]

Whatever the milestones, the date "must never be less than seven days from the date" the acknowledgment letter is sent. [cfr:comment 41(b)(2)(ii)-3]

Thresholds counted in days that decide which protections apply are fixed "as of the date a complete loss mitigation application is received". [cfr:12 CFR 1024.41(b)(3)]

If no sale is scheduled on that date, the application "is considered to have been received more than 90 days before any foreclosure sale", and protections fixed this way "remain in effect thereafter, even if a foreclosure sale is later scheduled or rescheduled". [cfr:comment 41(b)(3)-1] [cfr:comment 41(b)(3)-2]

## Reviewing a complete application

When a complete application arrives "more than 37 days before a foreclosure sale", Underwriting must finish its review and Letters must send the decision letter within 30 days of receipt. [cfr:12 CFR 1024.41(c)(1)]

Underwriting evaluates the borrower only for the investor's loan modification waterfall, which this workflow treats as the "loss mitigation options available to the borrower"; forbearance and repayment plans are offered by Collections outside the review and are not decided in it. [cfr:12 CFR 1024.41(c)(1)(i)]

The decision letter states which options, if any, Northfield "will offer to the borrower on behalf of the owner or assignee of the mortgage", the time the borrower has to accept or reject an offer, and, where a modification is denied, the right to appeal, the time to appeal and what an appeal requires. [cfr:12 CFR 1024.41(c)(1)(ii)]

How Underwriting evaluates is Northfield's own call; a review meets the requirement once Underwriting "makes a determination regarding the borrower's eligibility for a loss mitigation program". [cfr:comment 41(c)(1)-1]

The options available to a borrower are "those options offered by an owner or assignee of the borrower's mortgage loan"; programs Northfield runs for other investors are not available to that borrower. [cfr:comment 41(c)(1)-2]

Pilot, temporary and capped investor programs are available options. Where a borrower falls outside such a program's limits, the decision letter tells the borrower that "the investor requirement for the program is the basis for the denial". [cfr:comment 41(c)(1)-2.ii]

Letters may combine the decision letter with other required notices, such as an adverse action notice or a credit reporting notice, "unless otherwise prohibited by applicable law". [cfr:comment 41(c)(1)-4]

Waiting on a third party does not pause the review: Underwriting must "complete all possible steps in the process of evaluating a complete loss mitigation application" within the 30 days, including a decision that awaits only a mortgage insurer's approval. [cfr:comment 41(c)(4)(ii)-1]

## Incomplete applications and short-term plans

Underwriting must not make an offer "based upon an evaluation of any information provided by a borrower in connection with an incomplete loss mitigation application", except as the stalled-file and short-term rules below allow. [cfr:12 CFR 1024.41(c)(2)(i)]

Outreach offers made to a whole delinquency group without reviewing anything a borrower sent are outside that rule, because such an offer "is not based on any evaluation of information submitted by the borrower". [cfr:comment 41(c)(2)(i)-1]

If Intake has used reasonable diligence and a file stays incomplete "for a significant period of time under the circumstances without further progress by a borrower", Underwriting may, at its discretion, review the incomplete file and make an offer. Such an offer is outside the complete-application rules and does not count as the borrower's one complete review. [cfr:12 CFR 1024.41(c)(2)(ii)]

Collections may offer "a short-term payment forbearance program or a short-term repayment plan" on an incomplete application. Unless the borrower rejects it, Letters promptly sends a notice giving the plan's payment terms and duration, that it was offered on an incomplete application, that other options may be available, and that the borrower may still complete an application for a full review. [cfr:12 CFR 1024.41(c)(2)(iii)]

While the borrower is performing under such a plan, the Foreclosure Hold service blocks any first notice or filing, and Northfield "shall not move for foreclosure judgment or order of sale or conduct a foreclosure sale". [cfr:12 CFR 1024.41(c)(2)(iii)]

A short-term forbearance covers payments due over "periods of no more than six months". [cfr:comment 41(c)(2)(iii)-1]

A short-term repayment plan repays "no more than three months of past due payments" over a period of no more than six months. [cfr:comment 41(c)(2)(iii)-4]

A short-term plan does not suspend the other duties on the incomplete application: the completeness review, diligence and acknowledgment letter still apply, and if the borrower later completes the application Northfield "must still comply with all applicable requirements". [cfr:comment 41(c)(2)(iii)-2] [cfr:comment 41(c)(2)(iii)-3]

The plan notice states "the amount of each payment due during the program or plan", the date each payment is due, and whether the loan will be current at the end if the borrower complies. [cfr:comment 41(c)(2)(iii)-5.i]

Where a payment amount cannot yet be known, for example because an escrow computation year will end during the plan, the notice uses the best information reasonably available, "identifies which payment amounts may change", says those amounts are estimates, and gives the general reason. [cfr:comment 41(c)(2)(iii)-5.ii]

Letters sends the plan notice no later than five days, excluding legal public holidays, Saturdays and Sundays, after the offer; it "may provide the written notice at the same time the servicer offers" the plan, and a written offer holding every required element is enough. [cfr:comment 41(c)(2)(iii)-6]

While a borrower keeps to a short-term plan and asks for nothing more, Intake may pause collecting the remaining documents until near the plan's end, but it "must immediately resume reasonable diligence efforts" if the borrower falls behind or asks for more help; near the end of a forbearance, a borrower who is still delinquent is contacted about completing the application. [cfr:comment 41(b)(1)-4.iii]

An application is facially complete once the borrower sends every item the acknowledgment letter listed, when the letter listed none, or once a notice of complete application is due. If more information or a corrected document later turns out to be needed, the file is treated as complete for the foreclosure holds "until the borrower is given a reasonable opportunity to complete the application"; if the borrower then completes it, it counts as complete from the date it first became facially complete, except for the review clock, which runs from actual completion. [cfr:12 CFR 1024.41(c)(2)(iv)]

A reasonable opportunity means the borrower has been told what is still needed and given "sufficient time to gather the information and documentation necessary" to finish; how long depends on the facts. [cfr:comment 41(c)(2)(iv)-1]

If the borrower does not finish in that time, "the application shall be considered incomplete". [cfr:comment 41(c)(2)(iv)-2]

## Notice of complete application

Letters must send the notice of complete application within 5 days, excluding legal public holidays, Saturdays and Sundays, of receiving a complete application: Northfield "shall provide the borrower a written notice that sets forth" the items below. [cfr:12 CFR 1024.41(c)(3)(i)]

The notice states "That the loss mitigation application is complete" and the date Northfield received the complete application. [cfr:12 CFR 1024.41(c)(3)(i)(A)] [cfr:12 CFR 1024.41(c)(3)(i)(B)]

The notice states that Northfield "expects to complete its evaluation within 30 days of the date it received the complete application". [cfr:12 CFR 1024.41(c)(3)(i)(C)]

The notice tells the borrower that the complete application brings foreclosure protections. If no first notice or filing has been made, it says Northfield "cannot make the first notice or filing required to commence or initiate the foreclosure process" before the review is done; if one has been made, it says the foreclosure process has begun and no sale will be held before the review is done. [cfr:12 CFR 1024.41(c)(3)(i)(D)] [cfr:12 CFR 1024.41(c)(3)(i)(D)(1)] [cfr:12 CFR 1024.41(c)(3)(i)(D)(2)]

The notice also says more information may be needed later, in which case the review may take longer and the protections "could end if the servicer does not receive the information as requested", and that the borrower may have further protections under State or Federal law. [cfr:12 CFR 1024.41(c)(3)(i)(E)] [cfr:12 CFR 1024.41(c)(3)(i)(F)]

The date shown is "the most recent date the servicer received the complete loss mitigation application". [cfr:comment 41(c)(3)(i)-1]

A new notice goes out "every time a loss mitigation application becomes complete", unless an exception below applies. [cfr:comment 41(c)(3)(i)-3]

No notice of complete application is sent if the acknowledgment letter already said the application was complete and nothing has been requested since, if "The application was not complete or facially complete more than 37 days before a foreclosure sale", or if the decision letter has already been sent. [cfr:12 CFR 1024.41(c)(3)(ii)] [cfr:12 CFR 1024.41(c)(3)(ii)(A)] [cfr:12 CFR 1024.41(c)(3)(ii)(B)] [cfr:12 CFR 1024.41(c)(3)(ii)(C)]

## Documents from third parties

When Underwriting needs documents or information "not in the borrower's control", such as an investor or insurer approval, it must use reasonable diligence to get them. [cfr:12 CFR 1024.41(c)(4)(i)]

At a minimum, Underwriting requests them from the right party "Promptly upon determining that the servicer requires the documents or information", and by a date that lets the review finish within 30 days of receipt where practicable. [cfr:comment 41(c)(4)(i)-1] [cfr:comment 41(c)(4)(i)-1.i] [cfr:comment 41(c)(4)(i)-1.ii]

If items are still outstanding 30 days after the application became complete, Underwriting steps up its efforts, including "promptly verifying that it has contacted the appropriate party" and checking whether another party should supply them. [cfr:comment 41(c)(4)(i)-2]

Underwriting "must not deny a complete loss mitigation application solely because" third-party items are missing, except as the next rule allows. [cfr:12 CFR 1024.41(c)(4)(ii)(A)(1)]

If third-party items are still missing "for a significant period of time following the 30-day period" despite reasonable diligence, and investor rules do not allow a decision without them, Underwriting may deny the application and Letters sends the decision letter. A file waiting on third-party items stays in pending status with no letter to the borrower, and the third-party delay letter is produced only as an attachment to such a denial. [cfr:12 CFR 1024.41(c)(4)(ii)(A)(2)]

While third-party items are outstanding, Underwriting may send a decision letter on the options it can already decide and a revised letter once the items arrive; "Upon receiving such required documents or information, the servicer must promptly provide the borrower with the written notice". [cfr:12 CFR 1024.41(c)(4)(ii)(C)]

Denial is never required: Underwriting may still make an offer without the requested items, as the rule "does not require a servicer to deny a complete loss mitigation application". [cfr:comment 41(c)(4)(ii)-2]

## Denial reasons

When a complete application is denied for any trial or permanent loan modification, the decision letter gives "the specific reason or reasons for the servicer's determination" for each such option and, where relevant, says the borrower was not evaluated on other criteria. [cfr:12 CFR 1024.41(d)]

A denial based on an investor requirement names the owner or assignee and the requirement; saying only that an investor requirement applies, "without additional information specifically identifying the relevant investor or guarantor", is not enough. Where the investor sets a ranking of modification options, the letter may explain the ranking for options below the one offered. [cfr:comment 41(d)-1]

A denial based on a net present value result lists "the inputs used in the net present value calculation". [cfr:comment 41(d)-2]

Not offering an available modification is a denial of it, "notwithstanding whether a servicer offers a borrower a different loan modification option" or another option. [cfr:comment 41(d)-3]

Reasons are the actual reasons. Where the decision rules stop at the first failed criterion, the letter gives that reason and says other criteria were not reviewed; Northfield "is not required to determine or disclose whether a borrower would have been denied" on criteria it never considered. [cfr:comment 41(d)-4]

## Offers and acceptance

Where the complete application was received "90 days or more before a foreclosure sale", the offer letter may require an answer no earlier than 14 days after the offer is sent; where it was received less than 90 but more than 37 days before the sale, no earlier than 7 days after. [cfr:12 CFR 1024.41(e)(1)]

Northfield "may deem a borrower that has not accepted an offer" by that deadline to have rejected it, subject to the two rules that follow. [cfr:12 CFR 1024.41(e)(2)(i)]

A borrower who misses a trial plan's other acceptance requirements but makes the trial payments by the deadline must get "a reasonable period of time to fulfill any remaining requirements" for accepting the trial plan. [cfr:12 CFR 1024.41(e)(2)(ii)]

If the borrower appeals a modification denial, the deadline to accept an offer in the decision letter moves to 14 days after the appeal is received.

## Foreclosure holds

The Foreclosure Hold service blocks any first notice or filing for a judicial or non-judicial foreclosure until the borrower's "mortgage loan obligation is more than 120 days delinquent". The hold applies to every first filing, including where Northfield joins a foreclosure action brought by another lienholder on the same property. [cfr:12 CFR 1024.41(f)(1)] [cfr:12 CFR 1024.41(f)(1)(i)]

Loans where the foreclosure is based on "a borrower's violation of a due-on-sale clause" wait out the same 120-day delinquency hold as every other loan before referral. [cfr:12 CFR 1024.41(f)(1)(ii)]

Whether a document is the first notice or filing is "determined on the basis of foreclosure procedure under the applicable State law": in a judicial foreclosure, the earliest document filed with the court to start the action; under a power of sale, the earliest document recorded or published to start the process; where neither applies, the earliest document that sets a sale date. A document is not a first notice or filing merely because it must later be attached to one. [cfr:comment 41(f)-1] [cfr:comment 41(f)-1.i] [cfr:comment 41(f)-1.ii] [cfr:comment 41(f)-1.iii] [cfr:comment 41(f)-1.iv]

If a complete application arrives during the pre-foreclosure review period or before any first notice or filing, the Foreclosure Hold service blocks the first notice or filing unless one of three conditions holds. The first is that the decision letter found the borrower "not eligible for any loss mitigation option" and the appeal is unavailable, was not requested in time or was denied. [cfr:12 CFR 1024.41(f)(2)] [cfr:12 CFR 1024.41(f)(2)(i)]

The other two conditions are that the borrower "rejects all loss mitigation options offered by the servicer", or that the borrower "fails to perform under an agreement on a loss mitigation option". [cfr:12 CFR 1024.41(f)(2)(ii)] [cfr:12 CFR 1024.41(f)(2)(iii)]

If a complete application arrives after the first notice or filing but "more than 37 days before a foreclosure sale", Northfield may not move for foreclosure judgment or order of sale, or conduct a sale, unless one of the same three conditions holds. [cfr:12 CFR 1024.41(g)] [cfr:12 CFR 1024.41(g)(1)] [cfr:12 CFR 1024.41(g)(2)] [cfr:12 CFR 1024.41(g)(3)]

The bar covers dispositive motions such as motions for default or summary judgment; for a motion made before the complete application arrived, Northfield takes "reasonable steps to avoid a ruling on such motion" or the issuance of an order. [cfr:comment 41(g)-1]

When a complete application arrives, the Foreclosure Hold service instructs foreclosure counsel at once: Northfield "must instruct counsel promptly not to make a dispositive motion for foreclosure judgment or order of sale", to avoid a ruling on any pending motion, and to prevent any scheduled sale. Counsel's failure does not relieve Northfield. [cfr:comment 41(g)-3]

Other foreclosure steps, such as publication or mediation, may continue where the first notice or filing came before the complete application, so long as they do not cause "the issuance of a foreclosure judgment or order of sale" or a sale. [cfr:comment 41(g)-2]

The bar on a sale holds even when a trustee or other person "other than the servicer administers or conducts the foreclosure sale". [cfr:comment 41(g)-5]

## Appeals

Where the complete application was received "90 days or more before a foreclosure sale" or during the pre-foreclosure review period, the borrower may appeal the denial of any trial or permanent loan modification. [cfr:12 CFR 1024.41(h)(1)]

The Appeals desk accepts an appeal made "within 14 days after the servicer provides the offer" of a loss mitigation option in the decision letter. [cfr:12 CFR 1024.41(h)(2)]

Appeals are reviewed by "different personnel than those responsible for evaluating the borrower's complete loss mitigation application"; a supervisor of the first reviewers may hear an appeal if not directly involved in the first review. [cfr:12 CFR 1024.41(h)(3)] [cfr:comment 41(h)(3)-1]

Within 30 days of the appeal, the Appeals desk sends a determination letter saying whether Northfield will offer an option and, if so, how long the borrower has to accept or reject it or a prior offer. Northfield "may require that a borrower accept or reject an offer" after an appeal no earlier than 14 days after that letter, and the determination is not open to further appeal. [cfr:12 CFR 1024.41(h)(4)]

## Repeat applications

Northfield runs the full workflow on each application unless it has already done so for a complete application from the same borrower and the borrower "has been delinquent at all times since submitting the prior complete application". [cfr:12 CFR 1024.41(i)]

A borrower who became current after a prior review and later fell behind again gets the full workflow on the new application, including "a new notice of complete application". [cfr:comment 41(i)-1]

## Servicing transfers

An application is pending at transfer if it was covered by these rules and "had not been fully resolved before the transfer date"; it is pending and complete if it was complete under the prior servicer's criteria. [cfr:comment 41(k)-1]

For an application pending at transfer, Northfield works "within the timeframes that were applicable to the transferor servicer", counted from the prior servicer's receipt date, and every right and protection the borrower had before the transfer continues to apply. [cfr:12 CFR 1024.41(k)(1)(i)]

The transfer date is "the date on which the transferee servicer will begin accepting payments" on the loan, as shown on the notice of servicing transfer. [cfr:12 CFR 1024.41(k)(1)(ii)]

On every transfer, in or out, "a transferor servicer must timely transfer, and a transferee servicer must obtain from the transferor servicer" the documents a borrower submitted with an application. For an application that was outside these rules before the transfer, Northfield "is considered to have received the loss mitigation application on the transfer date". [cfr:comment 41(k)(1)(i)-1.i]

After boarding, Intake tells the borrower of any change to the application process, such as a new address for documents, and "which documents and information are necessary to complete the application". [cfr:comment 41(k)(1)(i)-1.ii]

Documents a borrower sends to the prior servicer after the transfer date are forwarded: "the transferor servicer must timely transfer, and the transferee servicer must obtain, such documents and information". [cfr:comment 41(k)(1)(i)-1.iii]

Inherited documents date from when the prior servicer received them, "even if such documents and information were received by the transferor servicer after the transfer date". A file facially complete with the prior servicer stays facially complete from that date, and one complete with the prior servicer but not under Northfield's criteria is treated as facially complete from the date it was complete. [cfr:comment 41(k)(1)(i)-2]

Northfield does not repeat a notice the prior servicer already sent for the same application; it "is not required to provide the notice again for that application". [cfr:comment 41(k)(1)(i)-3]

When a borrower applies after a transfer in, Intake first "reviews documents provided by the transferor servicer" to find missing items before asking the borrower for them. [cfr:comment 41(b)(1)-4.ii]

A prior servicer's complete review does not count as Northfield's for repeat applications: "A transferee servicer and a transferor servicer, however, are not the same servicer". [cfr:comment 41(i)-2]

### Notices due at transfer

If the acknowledgment letter was still due at transfer and the prior servicer had not sent it, Letters sends it "within 10 days (excluding legal public holidays, Saturdays, and Sundays) of the transfer date". [cfr:12 CFR 1024.41(k)(2)(i)]

Where Northfield sends that letter, no first notice or filing is made until after the reasonable date it gives, even if the loan is already past the 120-day mark; an application completed by that date "shall be treated as having done so during the pre-foreclosure review period". [cfr:12 CFR 1024.41(k)(2)(ii)] [cfr:12 CFR 1024.41(k)(2)(ii)(A)]

An application completed by that reasonable date gets the review, denial-reason and sale-hold rules even if it arrives "37 or fewer days before the foreclosure sale". [cfr:12 CFR 1024.41(k)(2)(ii)(B)]

These transfer rules add protections and take none away; the appeal rule and the 120-day first-filing bar still apply, since the rule "provides additional protections for borrowers but does not remove any protections". [cfr:comment 41(k)(2)(ii)-2]

If no milestone remains when the letter goes out, Letters still sets a reasonable date, which may be less than 30 days "but not less than seven days" after the letter. [cfr:comment 41(k)(2)(ii)-3]

### Complete applications at transfer

For a complete application pending at transfer, the review, the decision letter and any third-party document steps are due "within 30 days of the transfer date". [cfr:12 CFR 1024.41(k)(3)]

If Northfield's criteria call for more information or a corrected document on such a file, the file is facially complete "as of the date it was first facially complete or complete" with the prior servicer, and once it is completed Letters sends a notice of complete application. [cfr:comment 41(k)(3)-1]

A file incomplete under the prior servicer's criteria but complete under Northfield's "is considered a pending loss mitigation application complete as of the transfer date"; it is reviewed within 30 days of that date, and its notice of complete application gives the date the prior servicer received the documents that completed it. [cfr:comment 41(k)(3)-2]

### Appeals at transfer

An appeal of the prior servicer's decision that is unresolved at transfer, or is "timely filed after the transfer date", is decided by the Appeals desk if it can. If it cannot, the appeal becomes a pending complete application, reviewed only for the loan modification options the prior servicer denied. [cfr:12 CFR 1024.41(k)(4)]

For an inherited appeal it can decide, the Appeals desk must "complete the determination and provide the notice" within 30 days of the date the prior servicer received the appeal. [cfr:12 CFR 1024.41(k)(4)(i)]

Appeals sent to the prior servicer after the transfer date are forwarded: the prior servicer must transfer, and Northfield must obtain, "documents and information regarding such appeals". [cfr:comment 41(k)(4)-1]

Where the Appeals desk cannot decide an inherited appeal, for example because Northfield does not offer the denied modification or the prior servicer's records are inadequate, it "must permit the borrower to accept or reject any loss mitigation options offered by the transferor servicer", even ones Northfield does not offer. [cfr:comment 41(k)(4)-2]

### Offers open at transfer

Boarding imports each open offer from the prior servicer into the loan record, with its terms and the date it was sent.
