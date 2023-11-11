Prod platform networking issue.

Disabling iptables makes the routing work, therefore it's an iptables problem.

Control host routing needed:

    10.1.1.0/24 via 10.1.1.254 dev virbr0 
    10.2.1.1 via 10.7.6.212 dev wlan0 
    10.2.1.2 via 10.7.6.214 dev wlan0 
    10.2.2.1 via 10.7.6.212 dev wlan0 
    10.2.2.2 via 10.7.6.214 dev wlan0 
    10.2.3.1 via 10.7.6.212 dev wlan0 
    10.2.3.2 via 10.7.6.214 dev wlan0 
    ...

Physical hosts: allow ipv4 forwarding.

# /etc/pki/CA/cacert.pem missing

Causes inability for virt-manager to contact prod hosts.

Install gnutls-tools and generate the file.

    $ sudo xbps-install gnutls-tools
    $ certtool --generate-privkey > cakey.pem
    $ cat > ca.info <<EOF
    cn ACME Organization, Inc.
    ca
    cert_signing_key
    EOF
    $ certtool --generate-self-signed --load-privkey cakey.pem   --template ca.info --outfile cacert.pem
    $ cp cacert.pem /etc/pki/CA/

# QEMU connection string:

qemu+ssh://myuser@10.7.6.211/session

Passwordless login must be enabled on the account chosen.

