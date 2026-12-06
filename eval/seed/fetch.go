package main

// quicknetChain is drand quicknet's chain hash (ADR 0019, "Seed string").
const quicknetChain = "52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971"

// relays is the two drand relays a round is read from (the chief of
// staff's Rounds 12 and 14), api.drand.sh first: beacon.json holds its
// bytes verbatim.
var relays = []string{"https://api.drand.sh", "https://drand.cloudflare.com"}
