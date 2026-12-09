package infraview.baseline

import rego.v1

# Baseline guardrail: deny S3 buckets with public ACLs
deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket"
	rc.change.after.acl == "public-read"
	msg := sprintf("S3 bucket '%s' must not use public-read ACL", [rc.address])
}

# Baseline guardrail: deny security groups allowing 0.0.0.0/0 on SSH (22) or RDP (3389)
deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group"
	some rule in rc.change.after.ingress
	"0.0.0.0/0" in rule.cidr_blocks
	rule.from_port <= 22
	rule.to_port >= 22
	msg := sprintf("Security group '%s' exposes SSH (port 22) to 0.0.0.0/0", [rc.address])
}

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group"
	some rule in rc.change.after.ingress
	"0.0.0.0/0" in rule.cidr_blocks
	rule.from_port <= 3389
	rule.to_port >= 3389
	msg := sprintf("Security group '%s' exposes RDP (port 3389) to 0.0.0.0/0", [rc.address])
}
