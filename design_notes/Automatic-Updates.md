Can this be done in an Ansible playbook? Perhaps some Python site linting before kicking off the update?

How to do this? The problem with Void is the project doesn't have enough resources to maintain its own packages. Hence we get buggy packages sometimes.

# Known buggy packages

## nvidia

The official nVidia driver is known to not correctly install its kernel modules. This causes most kernel updates to hang on boot. I don't know why and I don't have a fix for it except for don't install a graphical subsystem at all, after all this is for servers not gaming systems.

## python3-pycparser, tzdata, open-iscsi

I think I've seen this with multiple Python packages. First, the update warns several times:

    failed to remove obsolete entry: ./usr/lib/python3.11/site-packages/pycparser-2.21-py3.11.egg-info : no such file or directory
    failed to remove obsolete entry: ./usr/lib/python3.11/site-packages/pycparser/ply : no such file or directory
    failed to remove obsolete entry: ./usr/lib/python3.11/site-packages/pycparser : no such file or directory

Confusingly, the path begins with a dot, which would imply pwd. This is only true if pwd is / !

We can fix this one by:

    sudo mkdir -p /usr/lib/python3.11/site-packages/pycparser-2.21-py3.11.egg-info /usr/lib/python3.11/site-packages/pycparser/ply

That's not what causes the update to stop, though. After the warning comes errors:

    [unpack] failed to extract file `./usr/lib/python3.12/site-packages/pycparser/ply': Directory not empty
    [unpack] failed to extract files: Directory not empty
    [unpack] failed to unpack files from archive: Directory not empty

This does crash the update. Again the path begins with a dot.

    sudo rm -r /usr/lib/python3.12/site-packages/pycparser/ply

I notice that the error contradicts the warning. Why? I don't know.

ERROR: open-iscsi-2.1.9_3: failed to remove obsolete entry `./usr/lib/libopeniscsiusr.so': No such file or directory
ERROR: open-iscsi-2.1.9_3: [unpack] failed to extract file `./etc/sv/iscsid/supervise': Directory not empty
ERROR: open-iscsi-2.1.9_3: [unpack] failed to extract files: Directory not empty
ERROR: open-iscsi-2.1.9_3: [unpack] failed to unpack files from archive: Directory not empty

# TLS breaks

    [root@helm ~]# xbps-install -S
    [*] Updating repository `https://repo-fastly.voidlinux.org/curre
    Certificate verification failed for /C=US/O=Internet Security Re
    SSL_connect returned 1
    ERROR: [reposync] failed to fetch file `https://repo-fastly.voiddata': Operation not permitted

To disable TLS verification when it breaks (renewed cert not in
store?), use the SSL_NO_VERIFY_PEER=true env var.

Test with:

    # xbps-install -S

What could be wrong?

    [root@helm ~]# update-ca-certificates --fresh

This refreshes the store but doesn't fix the issue.

Check time, make sure openssl is installed. libressl isn't acceptable, it must be openssl.

    SSL_NO_VERIFY_PEER=true xbps-install -f openssl
    SSL_NO_VERIFY_PEER=true xbps-install -ff ca-certificates

This fixes it. Not sure why, maybe it's the "ff" to ca-certificates.

# Disk space

Before the update, confirm we have sufficient disk space. This should be doable with a xbps-install dry-run and a report to... email? Healthchecks?

