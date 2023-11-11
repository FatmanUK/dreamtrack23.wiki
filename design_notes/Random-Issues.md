# virt-manager complains about missing /etc/pki/CA/cacert.pem

Install gnutls-tools package.

    certtool --generate-privkey > cakey.pem
    cat > ca.info <<EOF
    cn ACME Organization, Inc.
    ca
    cert_signing_key
    EOF
    certtool --generate-self-signed --load-privkey cakey.pem \
      --template ca.info --outfile cacert.pem
    cp cacert.pem /etc/pki/CA/

