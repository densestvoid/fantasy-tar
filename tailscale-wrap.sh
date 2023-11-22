#! /bin/sh

tailscaled --tun=userspace-networking &
tailscale up --authkey=$TS_AUTHKEY --hostname=$TS_HOSTNAME

"$@"

tailscale logout