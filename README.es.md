<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-en-dark.svg">
  <img alt="Hikari: panel VPN sobre el núcleo mihomo" src=".github/assets/banner-en-light.svg" width="100%">
</picture>

<br>

**Un panel VPN rápido y bonito sobre el núcleo [mihomo](https://github.com/MetaCubeX/mihomo): se instala con un solo comando y no hay que vigilarlo.**

[![Versión](https://img.shields.io/github/v/release/ShelbyHell/Hikari?color=f07a2e&label=versión&style=flat-square)](https://github.com/ShelbyHell/Hikari/releases)
[![Imagen](https://img.shields.io/badge/ghcr.io-shelbyhell%2Fhikari-2b8c9e?style=flat-square&logo=docker&logoColor=white)](https://github.com/ShelbyHell/Hikari/pkgs/container/hikari)
[![Licencia](https://img.shields.io/badge/licencia-GPL--3.0-2f9e6b?style=flat-square)](LICENSE)
[![mihomo](https://img.shields.io/badge/núcleo-mihomo%201.19.36-9e8eff?style=flat-square)](https://github.com/MetaCubeX/mihomo)

[English](README.md) · [Русский](README.ru.md) · [简体中文](README.zh-CN.md) · [فارسی](README.fa.md) · [Türkçe](README.tr.md) · **Español**

</div>

---

> [!IMPORTANT]
> **Un fork no oficial.** Hikari no está afiliado ni cuenta con el soporte del proyecto mikan. El soporte proviene únicamente del autor del fork ([ShelbyHell/Hikari](https://github.com/ShelbyHell/Hikari)). El mikan original está en [Miroshka000/mikan](https://github.com/Miroshka000/mikan).

## Instalación

En un servidor nuevo con Ubuntu 22.04+ o Debian 12+ (amd64 o arm64):

```bash
curl -fsSL https://github.com/ShelbyHell/Hikari/releases/latest/download/install.sh | sudo bash
```

El instalador pregunta el idioma del panel y un dominio opcional, comprueba que el dominio apunte al servidor, instala Docker si hace falta, elige sitios de camuflaje REALITY cerca de tu servidor e imprime tu enlace de administrador. Ejecuta `hikari` de nuevo en cualquier momento para abrir el menú de gestión.

Para añadir un nodo a un panel existente: la página **Nodos** del panel (o `hikari node add`) te da el comando con su clave:

```bash
curl -fsSL https://github.com/ShelbyHell/Hikari/releases/latest/download/install.sh | sudo bash -s -- --join KEY
```

Sin preguntas, para scripts: `… | sudo bash -s -- --yes --lang en --domain vpn.example.com --email you@example.com` (todos los parámetros: `hikari install --help`).

## Por qué Hikari

<table>
<tr>
<td width="50%" valign="top">

### 🛡️ Sobrevive a los bloqueos por sí solo
Hikari comprueba si los clientes reales siguen llegando a cada protocolo. Cuando un puerto se bloquea por el camino, mueve el protocolo a un puerto HTTPS libre; cuando un sitio de camuflaje REALITY deja de funcionar, elige uno nuevo cerca de tu servidor.

</td>
<td width="50%" valign="top">

### 📱 Cada app recibe lo que puede usar
Las suscripciones detectan la app (Happ, v2RayTun, Koala Clash, SlothClash, Clash Verge, FlClash, ClashFest, Hiddify, Shadowrocket y más) y le entregan solo los protocolos que realmente admite. Se acabó el «a mí no me funciona».

</td>
</tr>
<tr>
<td valign="top">

### 📊 Contabilidad exacta al byte
mihomo está integrado como biblioteca, así que el tráfico se cuenta por usuario en cada conexión, sin muestreo. Planes por tiempo y por gigabytes, días de facturación, límites de dispositivos y vinculación de dispositivos contra el uso compartido de claves.

</td>
<td valign="top">

### 🤖 Bot de Telegram y Mini App incluidos
Los suscriptores consultan su plan, sus dispositivos y las guías de conexión en un bot que configuras en el panel, abren la página de suscripción como Mini App de Telegram y reciben un aviso antes de que venza. También pueden comprar y renovar: Telegram Stars, tarjetas y SBP a través de YooKassa, o criptomonedas con CryptoBot. El panel entrega el enlace por sí mismo. Los envíos masivos respetan los límites de Telegram.

</td>
</tr>
<tr>
<td valign="top">

### 🪶 Ligero como una pluma
Go y PostgreSQL, tres contenedores pequeños. En un servidor en funcionamiento con clientes: **~14 MB de RAM** para el panel, **~50 MB** para la base de datos, **~40 MB** para el núcleo VPN.

</td>
<td valign="top">

### 🔒 Blindado por defecto
Enlace de administrador secreto en un puerto aleatorio, HTTPS con Let's Encrypt (incluso para una IP sin dominio), argon2id, 2FA con TOTP, protección CSRF, CSP estricta, registro de auditoría. Los contenedores se ejecutan sin root, en solo lectura y sin ninguna capability.

</td>
</tr>
<tr>
<td valign="top">

### 🌐 WARP y cascadas de servidores
Cada nodo puede tener su propio WARP, registrado con un clic o a partir de tu configuración de WireGuard, y los protocolos pueden salir por otro nodo del panel (cliente → nodo A → nodo B → internet). Los protocolos, dominios y redes elegidos toman esas salidas; todo lo demás va directo.

</td>
<td valign="top">

### 🧩 API y claves para integraciones
Una API REST documentada en el propio panel, con claves de solo lectura o de acceso completo para bots, facturación y monitorización.

</td>
</tr>
</table>

## Códigos promocionales

Los administradores pueden crear códigos de descuento y códigos de días o tráfico de
bonificación. Los suscriptores aplican los códigos en la Mini App de Telegram, que además
muestra su historial de canjes. El tráfico de bonificación puede ir al saldo principal o a
un pool elegido. Las facturas con descuento solo están disponibles con métodos de pago que
admiten reembolsos: Telegram Stars y los adaptadores que declaran soporte de reembolsos.
Así, Hikari puede devolver un pago si la reserva del código vence antes de que el proveedor
lo confirme.

## Acceso de soporte

Si necesitas ayuda, tú mismo abres un acceso temporal: Ajustes → Soporte, por 2, 6 o 24 horas, con el nivel «ver», «cambiar» o «terminal». Sin ese botón nadie, ni siquiera los desarrolladores de Hikari, entra en el panel: el proyecto no tiene acceso permanente a tus servidores y el panel no se conecta a ningún sitio por sí mismo. Cada acción del operador queda en el registro, el acceso se revoca con un botón y la terminal exige tu contraseña y 2FA y se graba. Para desactivar la función por completo, usa el interruptor de la misma tarjeta o ejecuta `hikari support-access off` en el servidor. Reglas del soporte de pago: [en el sitio](https://shelbyhell.github.io/Hikari/support/paid/).

## Protocolos

Hikari genera las claves de cada preset e incluye en la suscripción solo las conexiones compatibles con la aplicación.

| Protocolo | Apps Clash<br><sub>núcleo mihomo</sub> | Apps Xray<br><sub>Happ, v2RayTun</sub> | Apps sing-box<br><sub>Hiddify, Karing</sub> |
|---|:---:|:---:|:---:|
| VLESS · REALITY · Vision | ✅ | ✅ | ✅ |
| VLESS · REALITY · XHTTP | ✅ | ✅ | — |
| VLESS · REALITY · gRPC | ✅ | ✅ | ✅ |
| VLESS PQ (cifrado poscuántico) | ✅ | ✅ | — |
| Trojan · REALITY | ✅ | ✅ | ✅ |
| VLESS · TLS · XHTTP | ✅ | ✅ | — |
| VLESS · TLS · Vision | ✅ | ✅ | ✅ |
| VLESS · TLS · WebSocket | ✅ | ✅ | ✅ |
| Hysteria2 | ✅ | ✅ | ✅ |
| Hysteria2 · Gecko | ✅ 1.19.26+ | — | — |
| TUIC v5 | ✅ | — | ✅ |
| AnyTLS | ✅ | — | ✅ |
| TrustTunnel | ✅ | — | — |
| NaiveProxy · HTTPS / QUIC | ✅ 1.19.36+ | — | — |
| ShadowQUIC | ✅ | — | — |
| Mieru | ✅ | — | — |
| Shadowsocks-2022 ¹ | ✅ | ✅ | ✅ |
| Sudoku v1 ¹ | ✅ 1.19.17+ | — | — |
| Sudoku v2 | ✅ 1.19.36+ | — | — |
| Snell v3 ¹ | ✅ | — | — |
| Snell v4 / v5 ¹ | ✅ 1.19.26+ | — | — |
| Snell v6 ¹ | ✅ 1.19.34+ | — | — |
| VMess (configuración propia) | ✅ | ✅ | ✅ |

<sub>¹ Estos presets comparten una clave entre todos los usuarios, lo que impide medir o limitar el tráfico por usuario. NaiveProxy y Sudoku v2 usan credenciales individuales. Las versiones de la columna Clash corresponden al núcleo mihomo de la aplicación. Snell v6 con <code>userkey</code> requiere la versión 1.19.35 o posterior.</sub>

## Cómo funciona

```mermaid
flowchart LR
    A[Browser] -- HTTPS, secret link --> P[Hikari panel<br>users · plans · subscriptions]
    P -- unix socket / pinned TLS --> N1[hikari node<br>mihomo inside]
    P -- pinned TLS --> N2[remote node]
    C[VPN apps] -- REALITY · QUIC · … --> N1
    C --> N2
    C -. subscription .-> P
```

El panel y el nodo son dos procesos de una misma imagen. Actualiza o reinicia el panel y la VPN sigue funcionando. Añade nodos remotos con una clave de unión desde la página **Nodos**.

## Gestión del servidor

Ejecuta `hikari` para abrir el menú, o usa los comandos directamente:

| Comando | Qué hace |
|---|---|
| `hikari status` | contenedores, versiones, estado de salud, actualización disponible |
| `hikari logs [panel\|node]` | registros en vivo |
| `hikari url` | enlace de administrador |
| `hikari reset-password` · `reset-path` · `disable-2fa` | recuperar el acceso |
| `hikari update` | actualizar ahora (copia de seguridad antes, reversión automática) |
| `hikari backup` · `restore FILE` | copias de seguridad en `/opt/mikan/backups` |
| `hikari node …` · `hikari inbound …` | nodos y protocolos |
| `hikari targets scan` · `apply` | sitios de camuflaje REALITY cerca del servidor |
| `hikari join KEY` | en un nodo: tomar una clave nueva del panel |
| `hikari restart` | reiniciar los contenedores |
| `hikari doctor` | revisar el servidor: Docker, puertos, firewall, reloj, DNS, disco |
| `hikari support CÓDIGO` | enviar el diagnóstico a un ticket de soporte cuando el panel no responde |
| `hikari support-access on\|off` | permitir o prohibir el acceso de soporte en este servidor |
| `hikari uninstall` | detener y quitar el comando, conservando los datos |

## Actualizaciones

El panel busca una versión nueva una vez al día y muestra qué ha cambiado. Activa la **actualización automática** en los ajustes, o pulsa **Actualizar**: el actualizador del host descarga la imagen de GitHub Packages, hace una copia de seguridad, migra la base de datos, reinicia y revierte si la versión nueva no arranca en buen estado. Cada manifiesto de versión está firmado.

Si estás en la 0.4.4 o anterior, actualiza primero a la 0.4.5; el paso a la 0.5 y a PostgreSQL llega después también con el botón Actualizar. Si te saltaste la 0.4.5, el comando de instalación de arriba actualiza un servidor existente.

## Compilar desde el código fuente

```bash
docker buildx build -t Hikari:dev .            # panel + node image
cd web && pnpm install && pnpm dev            # admin UI with hot reload
MIKAN_TEST_DATABASE_URL=postgres://… go test ./...   # Go 1.27, a test PostgreSQL 18 and pg_dump
cd installer && cargo test                    # the installer (Rust)
```

El desarrollo se hace en la rama `dev`; los pull requests hacia `main` se compilan y se prueban, y las versiones se publican a partir de etiquetas.

## ⛔ Forks y compilaciones de terceros

> [!CAUTION]
> **El mikan oficial está solo aquí:** el repositorio `Miroshka000/mikan`, la imagen `ghcr.io/miroshka000/mikan` y las versiones firmadas con la clave de mikan. Los complementos oficiales solo vienen del catálogo `getmikan/marketplace`; el registro comunitario `getmikan/marketplace-community` lista complementos de terceros que mikan no revisa ni respalda. Todo lo demás no es mikan, se llame como se llame.
>
> **El proyecto mikan considera potencialmente inseguro todo fork y toda compilación de otras fuentes.**
>
> **Las compilaciones oficiales se pueden comprobar.** Cada versión se compila automáticamente a partir del código abierto de este repositorio y se firma, y el panel y el instalador solo aceptan actualizaciones con esa firma. De qué está hecha una compilación ajena solo lo sabe su autor.
>
> **Un fork no recibe nuestras actualizaciones.** No puede firmar versiones con la clave de mikan, así que las correcciones de errores y vulnerabilidades no le llegan hasta que su autor las traslade, si es que lo hace.
>
> **No damos soporte a forks.** No los revisamos y no somos responsables de errores, vulnerabilidades ni pérdida de datos en ellos. Las preguntas sobre compilaciones ajenas no se atienden ni en el chat ni en los issues.
>
> **El nombre no forma parte de la licencia.** La GPL v3 cubre el código, no el nombre mikan ni su logotipo (sección 7 de la GPL v3, ver [NOTICE.md](NOTICE.md) y [TRADEMARK.md](TRADEMARK.md)). Un fork debe usar otro nombre y no hacerse pasar por mikan.

## Licencia

Hikari es un fork de mikan, software libre bajo la [GNU GPL v3](LICENSE) con los términos adicionales de [NOTICE.md](NOTICE.md): conservar la atribución, no hacer pasar una versión modificada por la original, sin derechos sobre el nombre y el logotipo. Copyright (C) 2026 Miroshka and Mikan. Incluye [mihomo](https://github.com/MetaCubeX/mihomo) (GPL-3.0) y adapta partes de [3x-ui](https://github.com/MHSanaei/3x-ui) (GPL-3.0). Fuentes: Unbounded, Onest, JetBrains Mono (SIL OFL 1.1).

<div align="center">
<sub>Hikari — un fork no oficial de mikan</sub>
</div>
