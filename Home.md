You are reading the Dreamtrack23 wiki homepage. Also, the sun is hot and water is wet.

The name: it's 2023, and Dreamtrack is a name I've used since forever. Last year's project was Dreamtrack22. Imaginitive huh?

Construct a VM platform using Ansible. Storage by git-annex (yuk).

Runbook doesn't need to be YML format this time.

## dev dir
* dev-up.py
Boot the VMs.

* dev-inst.py
Install the VM software.

* dev-prep.py
Prepare the project for building.
1. Package repository
1. Ansible Vault
1. Disks

* dev-down.py
Shut down the VMs.

* dev-destroy.py
Destroy the cluster.

* dev-create.py
Create the cluster.

* dev-san.py
Make sure the host machines are ok.

* dev-smoke.py
Basic smoke tests for after installation.

## prod dir
* prod-up.py
Boot the VMs.

* prod-inst.py
Install the VM software.

* prod-prep.py
Prepare the project for building.
1. Package repository
1. Ansible Vault
1. Disks

* prod-down.py
Shut down the VMs.

* prod-destroy.py
Destroy the cluster.

* prod-create.py
Create the cluster.

* prod-san.py
Make sure the host machines are ok.

* prod-smoke.py
Basic smoke tests for after installation.

