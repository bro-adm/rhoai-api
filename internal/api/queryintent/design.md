Parser -> matcher finds the given label and return the value it has.

DomainControllers -> AITenantController / OrganizationController -> provides a get and intersect methods each implemented with its logic...
the intersecrt/match needs to be regex supported.

Intent -> has a parser implemtation and map of domain controllers to their key.
both thre parser matcher adn the domainn controllr map onto a specific key...

the intent provides a method that runs the matcher on a given query and then runs intersects and returns a list of the keys that existed in the qery from the desired matchers and the values from the controllers intersecrts and then another method overlaying that result.

note that this doesnt return an authoized true or false, this is just the intent parsed from the query as a matcher without any thing else...
