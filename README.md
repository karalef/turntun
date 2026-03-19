# turntun

turntun is a minimal TCP tunneling tool that proxies traffic over a TURN relay (e.g. VK Calls or Yandex Telemost) to bypass restrictive network whitelists.

> [NOTE]</br>
> It does not implement routing, multiplexed proxy protocols, or traffic shaping. It is designed to be used together with tools like Xray.

## Overview

turntun creates a point-to-point TCP tunnel between a client and a server using:

- TURN relay (VK / Telemost call)
- KCP (reliable UDP-based transport)
- smux (stream multiplexing)

### Key properties

- Works over TURN (no direct connectivity required)
- No encryption or obfuscation beyond TURN layer
- Stateless TCP forwarder
- Designed as a transport layer for other proxy tools


## How it works

1. You create a VK Call or Yandex Telemost session
2. The client allocates the TURN relay using the call link
3. KCP + smux tunnel is established through TURN relay
4. TCP traffic is forwarded transparently between endpoints

## Configuration

Copy example config:

```bash
cp client.example.json config.json
# or
cp server.example.json config.json
```

### Client
```json
{
    "listen": "127.0.0.1:56123",
    "forward": "1.1.1.1:56123",
    "vk": "https://vk.com/call/join/..."
}
```

#### Fields

- ```listen``` — local address to accept TCP connections
- ```forward``` — destination address (server side)
- ```vk``` — VK call invite link
- ```telemost``` — Yandex Telemost call invite link

### Server
```json
{
    "listen": "0.0.0.0:56123",
    "forward": "127.0.0.1:18221"
}
```
#### Fields

- ```listen``` — address to accept incoming tunnel connections
- ```forward``` — local destination (e.g. Xray server)

## Build and Run
### Local build
```bash
go build -o {client,server} ./cmd/{client,server}

# Both client and server use the same flag
./{client,server} -config config.json
```

### Docker

Uses the same config,json file

```bash
docker compose -f deploy/client/docker-compose.yml up -d
#or
docker compose -f deploy/server/docker-compose.yml up -d
```
