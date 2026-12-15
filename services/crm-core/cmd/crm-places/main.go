// crm-places (port 8127): where properties are on the map, its own container: each property with an address is placed at its ZIP
// code's centre, then looked up by the US Census Bureau's geocoder. It shares crm-core's code and database; only its queue is switched on.
package main

import crm "callerwhale/crm-core"

func main() { crm.MainJobs("places") }
