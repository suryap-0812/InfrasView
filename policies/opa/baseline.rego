package infraview.baseline

import rego.v1

insecure_acls := {"public-read", "public-read-write", "authenticated-read"}
public_cidrs := {"0.0.0.0/0", "::/0"}

# Baseline guardrail: deny S3 buckets with public ACLs
deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket"
	rc.change.after.acl in insecure_acls
	msg := sprintf("S3 bucket '%s' must not use public ACL '%s'", [rc.address, rc.change.after.acl])
}

# Baseline guardrail: deny security groups allowing public internet on SSH (22) or RDP (3389)
deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group"
	some rule in rc.change.after.ingress
	some cidr in public_cidrs
	cidr in rule.cidr_blocks
	rule.from_port <= 22
	rule.to_port >= 22
	msg := sprintf("Security group '%s' exposes SSH (port 22) to %s", [rc.address, cidr])
}

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group"
	some rule in rc.change.after.ingress
	some cidr in public_cidrs
	cidr in rule.cidr_blocks
	rule.from_port <= 3389
	rule.to_port >= 3389
	msg := sprintf("Security group '%s' exposes RDP (port 3389) to %s", [rc.address, cidr])
}
