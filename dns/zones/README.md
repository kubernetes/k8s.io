# Zone configs

Each zone has one file `$zone.yaml`, which is pushed by OctoDNS. Every zone
must also be listed in `../octodns-config.yaml`.

Be careful with NS records: every NS record creates a delegation to another
zone, and a delegation to a zone we do not control can be hijacked. Only add NS
records for zones we own and manage.
