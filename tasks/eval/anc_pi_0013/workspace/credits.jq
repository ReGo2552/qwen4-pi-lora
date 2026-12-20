# Choose the submitted directory when present; arrays keep editorial order.
. as $doc
| INDEX(($doc.people // $people[0])[]; .id) as $byid
| [$doc.pieces[] | {slug,byline:[.credits[] | . as $credit | $byid[$credit.who] | select(.!=null) | {name:.display,role:$credit.role}]}]
