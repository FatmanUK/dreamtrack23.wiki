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

