<!-- Translated from README.md, git blob 9ae9fb7bd438785142c76b46a18dab05795f277e. Do not edit by hand; update README.md and run the update-readme skill. -->
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-2db94d.svg)](LICENSE) [![CI (Linux)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml)
[![CI (Linux ARM64)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml)
[![CI (macOS)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml)

[English](README.md) · **Español** · [Français](README-fr.md) · [Deutsch](README-de.md) · [한국어](README-ko.md) · [简体中文](README-zh.md) · [日本語](README-ja.md)

<img src="docs/images/switchboard-logo.png" alt="switchboard" width="160">

# Switchboard

## *Here we go!*

![Una mujer de uniforme sonríe con calma ante una centralita telefónica llena de cables, 1967](docs/images/operators/offutt-1967.jpg)

**Todos llaman a la vez. Lo tienes controlado.**

**Ve a todos tus agentes de programación en una sola lista, responde al que espera sin abrir su ventana y deja que agentes de distintos fabricantes trabajen en equipo.**

Claude Code en tmux. Codex en screen. Gemini CLI en el servidor del sótano. Switchboard reúne todos tus
agentes de programación en un mismo cuadro, te muestra quién te necesita y los comunica entre sí.

Una telefonista nunca corría de un teléfono a otro. Veía todas las líneas a la vez, sabía cuál sonaba y
conectaba a las personas adecuadas. Ese oficio ha vuelto. Esta vez, quienes llaman son agentes de
programación.

![Cables de colores se conectan solos en una centralita](docs/images/cords.svg)

Para eso no hay que mudar nada. Tus agentes se quedan en los paneles de tmux, las sesiones de screen y los
terminales de [herdr-core](#herdr-core) donde ya están, en tu portátil y en tus servidores. No hay daemon ni
cuenta, y los agentes siguen en marcha aunque Switchboard no lo esté.

**Pruébalo:**

```sh
brew install jagottsicher/switchboard/switchboard   # on macOS or Linux
switchboard hooks install                           # the agents report their status
switchboard                                         # open the overview
```

En Debian, Ubuntu, Fedora u openSUSE, [usa los paquetes firmados](#instalación). Las sesiones de Claude Code y
Codex que ya están en marcha aparecen enseguida.

Doce agentes en tres máquinas: `tab` salta al siguiente que espera, un número le responde y `m` muestra lo que
los agentes se escriben entre sí.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/demo-phone.svg">
  <img src="docs/images/demo.svg" alt="La vista general en movimiento: una desarrolladora con doce agentes en tres máquinas responde a sus diálogos, les da nuevas tareas, lee los mensajes que se envían entre ellos e inicia un agente nuevo">
</picture>

¿Te gusta? [Una estrella](https://github.com/jagottsicher/switchboard) ayuda a que otros lo encuentren.

## Un día en la centralita

### 09:12: Uno espera desde que fuiste a por café

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/potsdam-1945.jpg">
  <img src="docs/images/operators/potsdam-1945-wide.jpg" alt="Una fila de telefonistas con auriculares trabaja codo con codo, sonriendo">
</picture>

Cinco agentes están ocupados. El sexto pidió permiso hace diecinueve minutos y ahí sigue, muy educado, en una ventana que no tienes abierta.

En el cuadro aparece arriba del todo. Pulsas su número, confirmas con `y` y sigues con lo tuyo. Y si de verdad estás tomando café, [te vibra el móvil](#notificaciones).

### 11:40: Claude no lo sabe. Codex sí.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/san-francisco-1918.jpg">
  <img src="docs/images/operators/san-francisco-1918-wide.jpg" alt="Telefonistas de la central china de San Francisco ante sus cuadros, 1918">
</picture>

Vienen de empresas distintas y trabajan en terminales distintas, quizá en máquinas distintas. Ponlos [en un equipo](#agentes-que-hablan-entre-sí) y se escriben, se mandan archivos y se despiertan cuando llega la respuesta.

Las reglas las pones tú: quién ve a quién y quién puede hablar con quién. Hay un registro, hay límites y hay una pausa.

### 14:05: Anna quiere mirar. No tocar.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-dix-1950.jpg">
  <img src="docs/images/operators/fort-dix-1950-wide.jpg" alt="Soldados risueños apoyados en un mostrador mientras dos telefonistas tramitan su llamada, hacia 1950">
</picture>

Tu compañera conoce ese código mejor que tú. [Comparte con ella esa sesión](#invitados), y solo esa. No necesita más que ssh y no recibe ninguna shell en tu máquina.

`view`, `send` o `attach`: tú decides, para cada persona y cada sesión. Todo lo que hace queda registrado, y retirar el acceso surte efecto al instante.

### 16:48: Dos agentes. Un archivo. Nadie se ha dado cuenta.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-richardson-1950.jpg">
  <img src="docs/images/operators/fort-richardson-1950-wide.jpg" alt="Tres telefonistas muy juntas ante una centralita pequeña, con los cables cruzados, 1950">
</picture>

Cada uno trabaja en su propio clon, a los dos les va bien, y ambos acaban de cambiar `checkout.ts`. Normalmente te enterarías mañana, en el merge.

Switchboard compara los clones, también entre máquinas, y marca ambos en rojo mientras el problema todavía es pequeño.

### 03:17: Se va la luz

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/montreal-1898.jpg">
  <img src="docs/images/operators/montreal-1898-wide.jpg" alt="Las largas filas de telefonistas de la central de Montreal, hacia 1898">
</picture>

Por la mañana pulsas `R`. Cada agente vuelve a su sitio de siempre, con su nombre de siempre, [en la conversación en la que estaba](#restauración-tras-un-reinicio). Vale para Claude Code y Codex, y también para los agentes que habías iniciado a mano.

*Las sesiones y las horas son inventadas; las teclas y los comandos son reales. Las [fotografías](docs/images/operators/README.md) son de dominio público y muestran a telefonistas de verdad en su trabajo.*

## Así se ve

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/overview-phone.svg">
  <img src="docs/images/overview.svg" alt="La vista general de Switchboard: sesiones con el estado de sus agentes y la pantalla en color de la seleccionada">
</picture>

La lista muestra tus agentes, se ejecuten en tmux o en screen: primero los que te esperan, después
los que están trabajando o inactivos y, al final, las sesiones de screen normales. Las sesiones con
el prefijo `agents:` se ejecutan en otra máquina, y `guests: anna (payment-gateway)` en el título
indica que hay un invitado conectado que está mirando esa sesión. Debajo de la lista, Switchboard
muestra la pantalla de la sesión seleccionada, con sus colores. Su línea de título contiene los
límites de uso de la cuenta del agente como barras (`5h ████▏ 84%`: cada bloque representa un 20 %;
naranja a partir del 80 % y rojo a partir del 90 %) y, cuando la pantalla contiene más de lo que
cabe, la indicación de que `pgup` desplaza hacia atrás.

### Chat entre usuarios

Tú y tus invitados habláis justo al lado de la pantalla de una sesión, sin salir de la vista
general: `c` abre la sala de la sesión seleccionada y `C` una sala directa para dos. Cada nombre
tiene su propio color, `/who` muestra quién lee la conversación y una línea que empieza por `/` es
un comando. Nada del chat se escribe nunca en una sesión ni lo lee un agente. Consulta
[Chat](#chat).

![El propietario y dos invitados chatean junto a la pantalla de un agente que trabaja en una rama de funcionalidad](docs/images/chat-demo.svg)

¿Buscas un lugar donde ejecutar agentes, con una aplicación para el escritorio y el móvil? Eso lo hace bien
[herdr](#switchboard-y-herdr). Switchboard conecta a los agentes allí donde ya se ejecutan, en tmux, GNU screen
y herdr-core, y sus equipos deciden quién puede hablar con quién.

## Contenido

- [Un día en la centralita](#un-día-en-la-centralita)
- [Así se ve](#así-se-ve)
- [Qué puedes hacer](#qué-puedes-hacer)
- [Trabajar con tmux y screen](#trabajar-con-tmux-y-screen)
- [Switchboard y herdr](#switchboard-y-herdr)
- [Requisitos](#requisitos)
- [Instalación](#instalación)
- [Inicio rápido](#inicio-rápido)
- [Vista general interactiva](#vista-general-interactiva)
- [Comandos](#comandos)
- [Estado de los agentes](#estado-de-los-agentes)
- [Restauración tras un reinicio](#restauración-tras-un-reinicio)
- [Notificaciones](#notificaciones)
- [Varios hosts](#varios-hosts)
- [Agentes que hablan entre sí](#agentes-que-hablan-entre-sí)
- [Invitados](#invitados)
- [Chat](#chat)
- [Limitaciones conocidas](#limitaciones-conocidas)
- [Estructura del código](#estructura-del-código)
- [Hoja de ruta](#hoja-de-ruta)
- [Seguridad](#seguridad)
- [Licencia](#licencia)

## Qué puedes hacer

- **Ve todos los agentes de un vistazo.** La vista general lista los agentes de tus paneles de tmux
  y todas tus sesiones de screen, y marca los agentes como `waiting`, `working` o `idle`. Los que te
  esperan aparecen primero, y `tab` salta de uno al siguiente.
- **Mira sin conectarte.** La pantalla de la sesión seleccionada se muestra en vivo debajo de la
  lista. `peek` hace lo mismo en la línea de comandos.
- **Consulta lo que pasó mientras no estabas.** `h` muestra el historial de un agente: cuándo
  trabajó, esperó y estuvo inactivo, durante cuánto tiempo, qué herramientas usó y qué preguntó.
- **Escribe en una sesión.** Envía una línea de texto, o solo Enter, sin conectarte. Arrastra o
  pega un archivo local sobre una sesión remota, o menciónalo en la línea que envías, y Switchboard
  lo sube primero.
- **Vigila los límites de uso.** La vista general muestra cuánto se ha consumido del límite de uso
  de cinco horas y del semanal de la cuenta del agente seleccionado, en naranja a partir del 80 % y
  en rojo a partir del 90 %.
- **Vigila git.** Una columna muestra la rama del directorio de cada sesión, cuántos commits lleva
  de adelanto o de retraso respecto a su upstream y qué ha cambiado. Cuando dos agentes modifican el
  mismo archivo en clones distintos de un repositorio, en esta máquina o en otras, ambos se marcan
  en rojo antes de que su trabajo se encuentre en un merge.
- **Recibe avisos.** Cuando un agente empieza a esperarte o termina su turno, Switchboard puede
  enviar un mensaje push a través de ntfy, mostrar una notificación de escritorio, ejecutar un
  comando tuyo o hacer sonar la campana en la vista general.
- **Responde a diálogos.** Cuando un agente pide permiso u ofrece opciones, elige una desde la
  vista general. Switchboard te pide que confirmes la etiqueta y no envía nada si el diálogo ha
  cambiado entretanto. Añade un texto para decir qué debe hacer el agente en su lugar, o para
  responder a una pregunta con tus propias palabras.
- **Conéctate cuando lo necesites.** `enter` se conecta al panel o a la sesión; `Ctrl-b d` en tmux y
  `Ctrl-a d` en screen te devuelven a la vista general.
- **Inicia agentes.** `n` en la vista general inicia un agente en una nueva sesión desconectada en
  el directorio que escribas, en cualquier host, y `N` inicia ahí una shell normal; `tab` completa
  el directorio; después eliges el comando del agente, con flags y variables de entorno, entre
  perfiles, o lo editas. Las sesiones nuevas se nombran según el directorio y lo que se ejecuta en ellas, y
  reciben el tamaño de tu terminal. `switchboard new` inicia un agente desde la línea de comandos.
- **Retoma el trabajo tras un reinicio.** Las sesiones no sobreviven a un reinicio de la máquina.
  Switchboard recuerda lo que se ejecutaba en tus sesiones de screen y qué agentes se ejecutaban en
  tmux, y las vuelve a iniciar con una tecla: cada una en su antiguo directorio y con su antiguo
  nombre, los agentes retomando su conversación, y los demás comandos escritos en una shell nueva.
  Esto también funciona con sesiones iniciadas sin Switchboard y en otros hosts.
- **Vigila varias máquinas.** Las sesiones de otros hosts a los que llegas con ssh aparecen en la
  misma vista general y se usan de la misma manera. `switchboard host install` configura un host
  en un solo paso.
- **Deja que los agentes colaboren.** Los agentes de un equipo se ven entre sí, intercambian
  mensajes y archivos y se esperan unos a otros; un agente inactivo se despierta cuando le llega
  un mensaje, también entre máquinas, donde basta una clave que solo sirve para el relay. Límites,
  un registro y una pausa lo mantienen bajo control. Cada equipo tiene su propio color, que
  aparece como un carril junto a sus miembros en la lista de sesiones y como fondo tras su nombre
  en `switchboard team`, y sus miembros se mantienen juntos en la lista.
  Las [instrucciones permanentes de un equipo](#instrucciones-de-equipo) llegan a cada miembro en
  cada sesión nueva o reanudada.
- **Deja entrar a otros.** Comparte sesiones con colegas, que se conectan con cualquier cliente
  ssh y ven solo lo que compartiste: para mirar, para enviar entradas y responder a diálogos, o
  para conectarse. Todo lo que hacen queda registrado, y retirar una compartición surte efecto al
  instante.
- **Chatea con ellos.** Tú y tus invitados os escribís en la vista general: en la sala de una
  sesión, junto a su pantalla, o directamente. Nada de lo que se escribe en el chat llega a un agente.
- **Completar con Tab.** Los comandos, sesiones, equipos, invitados, hosts e incluso las opciones de un
  diálogo abierto se completan en bash, zsh y fish; consulta
  [Autocompletado con Tab](#autocompletado-con-tab).
- **Trabaja con varios agentes.** Claude Code, Codex, Gemini CLI, Qwen Code y GitHub Copilot CLI
  informan de su estado mediante hooks, aider mediante su comando de notificación, y cualquier
  script u otro agente con `switchboard notify`.

## Trabajar con tmux y screen

Switchboard funciona con tmux y con GNU screen, y los mezcla. No necesita ningún ajuste: se usa lo
que esté instalado, y basta con uno de los dos. Parte de una manera de trabajar y encaja mejor si la
sigues:

1. **Un agente por panel o sesión.** Da a cada agente su propia ventana de tmux o su propia sesión
   de screen, normalmente una por proyecto o clon de Git. Ponle el nombre del proyecto, porque te
   diriges a los agentes por su nombre:

   ```sh
   tmux new -s api -n api -c ~/src/api      # tmux: the name of the window counts
   screen -S api                            # screen: the name of the session counts
   ```

   Después inicia el agente en ella. O hazlo en un solo paso, con la sesión marcada como agente
   desde el principio:

   ```sh
   switchboard new api --in tmux -C ~/src/api -- your-agent --resume
   switchboard new api --in screen -C ~/src/api -- your-agent --resume
   ```

2. **Desconéctate, no cierres nunca.** Sal con `Ctrl-b d` en tmux y con `Ctrl-a d` en screen. El
   agente sigue funcionando, también cuando se corta tu conexión ssh, y puedes volver a él en
   cualquier momento.
3. **Trabaja desde la máquina que ejecuta los agentes.** Entra con `ssh -t host` e inicia allí
   `switchboard` (o `swb`). Para que la propia vista general sobreviva a las desconexiones, iníciala
   en una ventana de tmux o una sesión de screen propia.
4. **Conéctate solo para el trabajo de verdad.** Usa la vista general para ver quién te necesita,
   responder a diálogos sencillos y enviar respuestas cortas. Conéctate con `enter` cuando quieras
   hablar largo y tendido con un agente, y desconéctate para volver a la vista general.

### Qué es distinto

| | tmux | GNU screen |
|---|---|---|
| Aparece en la lista | cada panel que ejecuta un agente; las shells y los editores de otros paneles quedan fuera | cada sesión, también las shells simples |
| Nombre | el de la ventana si le diste uno, si no el de su directorio; un segundo agente en la ventana es `NAME-2`; un panel que mueves junto a otros conserva su nombre | el de la sesión |
| Cambiar el nombre; los equipos lo siguen | `tmux rename-window -t api gateway` | `screen -S api -X sessionname gateway` |
| `enter` | muestra el panel en una vista propia | `screen -x` |
| Volver a la vista general | `Ctrl-b d`; si la vista general se ejecuta en el mismo tmux, la tecla que tmux muestra al conectarte | `Ctrl-a d`; `Ctrl-a a d` si la vista general se ejecuta en screen |
| Otros conectados a él | conservan su ventana y su tamaño, salvo que miren la misma ventana | reciben el tamaño de tu terminal |
| Líneas para desplazarse hacia atrás | 2000, o `history-limit` | 1000 si la inició Switchboard, si no 100, o `defscrollback` |
| Ratón | tmux tiene su propio interruptor, `set -g mouse on` u `off` | `M` en la vista general |
| Agente terminado | un panel que iniciaste a mano sigue en la lista como `exited` hasta que se cierra | la sesión se queda hasta que termina su shell |
| [Restaurar tras un reinicio](#restauración-tras-un-reinicio) | los agentes, cada uno en su antigua sesión de tmux | cada sesión, también las shells simples |
| [Compartir con invitados](#invitados) | solo el panel del agente; lo compartido antes de 0.25.0 cubre solo screen hasta que lo compartas de nuevo | la sesión |
| Necesario | 3.2 o posterior; 3.0 funciona, pero da a todos el tamaño de la terminal más pequeña | 4.09 o posterior |

Todo lo demás es igual en ambos: estado, pantalla en vivo, historial, escribir, responder a
diálogos, mensajes, despertar, equipos, límites de uso, notificaciones, otros hosts y reiniciar
agentes en su sitio.

La lista indica en qué lugar de tmux está un agente, como en `tmux work:2.1`, y lo sigue cuando
mueves su panel. Cuando termina el servidor de tmux, por sí solo o con la máquina, sus agentes se
pueden restaurar, cada uno en su antigua sesión de tmux. Un invitado que se conecta a un agente en
tmux ve solo su panel, nunca tus otras ventanas.

### Dónde se inician los agentes nuevos

`n` y `N` en la vista general empiezan con tmux y, a partir de ahí, con el último que usaste en ese
host; `up` y `down` eligen el otro. `switchboard new` usa aquel en el que se ejecuta él mismo; si
no, screen, o tmux donde screen no está instalado o es tan antiguo como el que trae macOS; `--in
tmux` y `--in screen` eligen para una sola llamada. Para empezar siempre con el mismo, defínelo en
`~/.config/switchboard/config.toml`:

```toml
[start]
multiplexer = "tmux"
```

Cuál usar es cosa tuya. tmux es más común y muestra varios paneles uno al lado de otro. Con screen,
cada sesión es un proceso propio, así que una que falla no arrastra a ninguna otra; tmux las
mantiene todas en un solo servidor.

### herdr-core

Switchboard también funciona con [herdr-core](https://github.com/herdrdev/herdr-core), el entorno de
ejecución que hay debajo de la aplicación Herdr. Sus agentes aparecen en la misma lista y pueden
estar en los mismos equipos. Lo que vale para tmux vale también aquí, salvo lo siguiente:

- **Encontrar agentes.** Un agente que comunica su estado a herdr-core aparece por sí solo, igual
  que uno cuyos hooks o cuya pantalla conoce Switchboard. Mirar nunca inicia herdr-core.
- **Iniciar agentes.** `--in herdr-core`, `up` y `down` en la vista general, o `multiplexer =
  "herdr-core"`. Esto inicia herdr-core si no está en marcha.
- **Volver a la vista general** con `Ctrl-\`. Los invitados salen con `Ctrl-b d`.
- **Cambiar el nombre.** herdr-core no puede cambiar el nombre de un terminal, así que el nombre
  está en una etiqueta: `herdr-core label t7 switchboard.name=gateway`.
- **Conectado o no.** herdr-core no lo indica, así que la lista no lo muestra.
- **Restaurar.** Switchboard vuelve a iniciar los agentes, en el mismo terminal si herdr-core lo
  conservó (`--keep`).
- **Compartir.** Lo que compartiste antes de que Switchboard conociera herdr-core no lo incluye
  hasta que lo compartas de nuevo.
- **Sin muros por dentro.** Cada agente en herdr-core puede leer y usar todos sus terminales con el
  comando de herdr-core. Los equipos no cambian eso.

La aplicación de terminal anterior, herdr 0.9, tiene sus propios terminales. Switchboard no los
muestra.

### Consejos

- **Un servidor de tmux propio.** Los agentes de un servidor distinto del predeterminado (`tmux -L`,
  o un `TMUX_TMPDIR` propio) se encuentran por sus hooks.
- **Agentes que vuelves a lanzar.** `tmux respawn-pane` empieza una sesión nueva para Switchboard:
  los mensajes sin leer de la antigua se pierden. `switchboard restart` los conserva.
- **Modo de copia y paneles sincronizados.** Switchboard se niega a escribir en un panel de tmux en
  modo de copia, donde el texto se perdería, y mientras `synchronize-panes` esté activo, donde
  llegaría a todos los paneles de la ventana.
- **Ventanas de screen.** Una sesión de screen puede tener varias ventanas. Los agentes que informan
  mediante hooks también informan de su ventana, y Switchboard lee esa ventana y escribe en ella.
  Sin hooks usa la ventana 0, así que inicia el agente en la primera ventana o usa `-w` con `peek`,
  `type` y `answer`. En tmux, cada agente tiene su propia entrada, así que no hay nada que elegir.
- **La vista general dentro de tmux o screen.** Su propia sesión aparece marcada con `(here)` en
  screen y no es posible conectarse a ella. Dentro de tmux, `enter` cambia al panel en lugar de
  anidar un tmux en otro.
- **Scrollback.** `PgUp` en la vista general y `peek -n 0` lo muestran. Para tener más líneas, pon
  `set -g history-limit 10000` en `~/.tmux.conf`, o `defscrollback 10000` en `~/.screenrc`; ambos
  valen para las ventanas que se abran después del cambio.
- **Varios espectadores.** Puedes conectarte al mismo agente desde varias terminales a la vez. Todos
  escriben en el mismo agente.
- **El ancho de tu terminal.** En tmux, quienes miran la misma ventana comparten su tamaño. En
  screen, conectarse mediante Switchboard ajusta la ventana a tu terminal, también cuando sigue
  conectada en algún sitio otra más ancha o más estrecha; un simple `screen -x` conserva entonces el
  tamaño antiguo. La otra terminal sigue conectada y muestra el nuevo tamaño; pulsa allí `Ctrl-a F`
  para ajustar de nuevo la ventana a ella.
- **Tras actualizar desde una versión anterior a 0.23.0**, ejecuta `switchboard mcp install` una vez
  más: ahora también pasa `TMUX` y `TMUX_PANE`, para que los agentes en tmux puedan usar las
  herramientas.

## Switchboard y herdr

[herdr](https://herdr.dev) es otra herramienta de código abierto para ejecutar muchos agentes de
programación en la terminal. Ambas muestran de un vistazo qué agente trabaja, cuál ha terminado y
cuál te espera, y ambas llegan a otras máquinas por ssh. Se apoyan en bases distintas:

- **herdr es un multiplexor de terminal propio**, reconstruido en torno a los agentes. Los agentes
  se ejecutan en sus paneles, pestañas y espacios de trabajo, un servidor en segundo plano los
  mantiene en marcha cuando te desconectas, y ves varios agentes en vivo uno al lado de otro.
- **Switchboard es una sala de control sobre lo que ya tienes:** tmux, GNU screen y [herdr-core](#herdr-core). Los agentes se ejecutan en paneles
  y sesiones normales, incluidos los que iniciaste a mano, y siguen funcionando sin Switchboard, que
  no ejecuta ningún daemon. Miras una pantalla a la vez y te conectas para el trabajo de verdad.

| | herdr (aplicación de terminal) | Switchboard |
|---|---|---|
| Los agentes se ejecutan en | paneles del propio servidor de herdr | tus paneles de tmux, sesiones de GNU screen y terminales de herdr-core, también los existentes, mezclados en una sola lista |
| Cuando la herramienta desaparece | el servidor de herdr los conserva; tras un reinicio completo del servidor vuelve la disposición, pero no los procesos | tmux, screen o herdr-core los conserva; Switchboard no tiene ningún servidor que perder |
| Varios agentes a la vez | paneles en mosaico, en vivo uno al lado de otro | una lista con el estado y la pantalla en vivo del agente seleccionado |
| Estado | el proceso del agente y la parte inferior de su pantalla, mediante reglas de detección para más de 20 agentes; algunos agentes informan ellos mismos de su estado | hooks de Claude Code, Codex, Gemini CLI, Qwen Code y GitHub Copilot CLI, el comando de notificación de aider y `switchboard notify` para todo lo demás; lectura de la pantalla como respaldo para Claude Code y Codex |
| Diálogos | escribir en el panel, o enviar teclas a través de la API de socket | se leen de la pantalla y se responden por la etiqueta de una opción, desde la vista general o la línea de comandos, comprobados contra lo que mostraba el diálogo |
| Otras máquinas | `herdr machine add`, por SSH, con un servidor de herdr en cada máquina | `[[host]]` en la configuración, a través de tu ssh del sistema con `~/.ssh/config`; nada se ejecuta en el host entre usos |
| Agentes que colaboran | una API de socket mediante la cual los agentes abren paneles, leen otros paneles, escriben en ellos y se esperan unos a otros; su documentación no describe ningún control de acceso entre agentes | mensajes y archivos mediante herramientas MCP; los equipos deciden quién puede ver a quién y hablar con quién, los agentes inactivos se despiertan, con límites, una pausa y un registro, también entre hosts; los agentes nunca escriben en las terminales de otros |
| Otras personas | varios clientes pueden conectarse a un servidor; no se describe un acceso para invitados | [invitados](#invitados) a través del propio servidor SSH de Switchboard, con view, send o attach por sesión, y un registro de auditoría |
| Notificaciones | dentro de herdr, en la terminal o como notificaciones del sistema, con sonidos | campana de la terminal, escritorio, push de ntfy o cualquier comando |
| Plataformas | Linux, macOS, Windows | Linux, macOS y los BSD, dondequiera que funcione tmux o GNU screen |
| Licencia | Apache-2.0 | Apache-2.0 |

herdr te conviene si quieres un nuevo espacio de trabajo de terminal construido en torno a los
agentes, con paneles uno al lado de otro y detección para muchos agentes. Se ocupa de los agentes de
sus propios paneles; según su documentación, no mira dentro de las sesiones de tmux. Switchboard te
conviene si tus agentes viven en tmux o screen, en tu máquina o en servidores, y deben quedarse ahí,
y si quieres responder a sus diálogos sin conectarte, dejar entrar a otras personas con derechos
limitados o dejar que los agentes colaboren bajo las reglas que tú fijes. La
[wiki](https://github.com/jagottsicher/switchboard/wiki/switchboard-and-herdr) tiene los detalles.

Los datos sobre herdr proceden de su documentación en herdr.dev de diciembre de 2026 (versión 0.9.5)
y describen su aplicación de terminal; herdr ofrece además una aplicación nativa y otra móvil por
separado. Pueden haber cambiado desde entonces; las correcciones son bienvenidas como issues.

### Qué aporta Switchboard

Cada una de estas herramientas hace algo mejor que Switchboard: herdr y las aplicaciones de escritorio de los
fabricantes tienen ventanas una junto a otra, funcionan en Windows y ofrecen aplicaciones para el móvil.
Switchboard está para lo que queda entre ellas:

- **Todos los lugares en una lista.** tmux, GNU screen y herdr-core, en todas tus máquinas.
- **Mensajes entre fabricantes.** Claude Code llega por sí mismo a sus otras sesiones. Switchboard lo conecta
  además con Codex, Gemini CLI, Qwen Code y GitHub Copilot CLI, con archivos, un buzón y un registro.
- **Reglas entre agentes.** Los equipos deciden quién ve a quién y quién habla con quién.
- **Otras personas, solo en sesiones concretas.** Los [invitados](#invitados) miran, escriben o se conectan, y
  nada más.
- **Diálogos respondidos por su etiqueta**, tras comprobar que sigue abierto el mismo diálogo.
- **Un aviso antes del merge**, cuando agentes en clones distintos cambian el mismo archivo.

Dentro de herdr-core, cada agente puede usar todos los terminales con el comando del propio herdr-core. Los
equipos de Switchboard no cambian eso.

## Requisitos

- Linux u otro sistema tipo Unix
- tmux (3.2 o posterior) o GNU screen (probado con 4.09 y 5.0); basta con uno de los dos
- Opcional: [herdr-core](https://github.com/herdrdev/herdr-core), probado con 0.1.23
- Go 1.26 o posterior para compilar desde el código fuente
- Para otros hosts: acceso ssh sin petición de contraseña, por ejemplo con una clave en tu agente
  ssh

## Instalación

### Gestores de paquetes

Debian, Ubuntu y sus derivados (amd64, arm64, armhf) instalan Switchboard desde su repositorio apt
firmado:

```sh
curl -fsSL https://pkg.switchboard.jens-schendel.com/signing-key.asc | sudo gpg --dearmor -o /usr/share/keyrings/switchboard.gpg
echo "deb [signed-by=/usr/share/keyrings/switchboard.gpg] https://pkg.switchboard.jens-schendel.com/apt stable main" | sudo tee /etc/apt/sources.list.d/switchboard.list
sudo apt update
sudo apt install switchboard-tui
```

Fedora, RHEL y sus derivadas usan el repositorio rpm:

```sh
sudo rpm --import https://pkg.switchboard.jens-schendel.com/signing-key.asc
sudo tee /etc/yum.repos.d/switchboard.repo <<'EOF'
[switchboard]
name=switchboard
baseurl=https://pkg.switchboard.jens-schendel.com/rpm/stable/$basearch
enabled=1
gpgcheck=1
gpgkey=https://pkg.switchboard.jens-schendel.com/signing-key.asc
EOF
sudo dnf install switchboard-tui
```

openSUSE usa el mismo repositorio, pero necesita su propio archivo, porque allí tres cosas son
distintas: zypper lee `/etc/zypp/repos.d/`, no `/etc/yum.repos.d/`; su `gpgcheck=1` exigiría
además una firma del índice del repositorio, que este repositorio no lleva (dnf no comprueba el
índice por omisión, y por eso el bloque anterior sí puede usarlo); y openSUSE incluye un paquete
propio y ajeno llamado `switchboard` — la aplicación de ajustes de elementary OS — con un número
de versión mucho más alto, así que `priority` es lo que evita que este quede sobrescrito por aquel:

```sh
sudo rpm --import https://pkg.switchboard.jens-schendel.com/signing-key.asc
sudo tee /etc/zypp/repos.d/switchboard.repo <<'EOF'
[switchboard]
name=switchboard
baseurl=https://pkg.switchboard.jens-schendel.com/rpm/stable/$basearch
enabled=1
priority=90
pkg_gpgcheck=1
repo_gpgcheck=0
gpgkey=https://pkg.switchboard.jens-schendel.com/signing-key.asc
EOF
sudo zypper refresh
sudo zypper install switchboard-tui
```

Cada paquete se sigue comprobando contra la clave de firma — eso es lo que hace `pkg_gpgcheck=1` —
y `zypper update` informa entonces «the following package update will NOT be installed:
Switchboard» en lugar de sustituirlo por el paquete ajeno.

En macOS y Linux, Homebrew lo instala desde su tap:

```sh
brew install jagottsicher/switchboard/switchboard
```

Los paquetes de apt y dnf traen GNU screen si no hay ni screen ni tmux. Colocan `switchboard` en `/usr/bin` (Homebrew:
en su propio `bin`) y añaden el nombre corto `swb`. Las actualizaciones llegan con el habitual
`apt upgrade`, `dnf upgrade`, `zypper update` o `brew upgrade`. Los archivos `.deb` y `.rpm`
también se adjuntan a cada versión.

El paquete se llama `switchboard-tui` y no `switchboard`, porque un programa ajeno con ese
nombre — la aplicación de ajustes de elementary OS — está empaquetado en muchas distribuciones con
un número de versión mucho más alto, al que apt y zypper se irían en su lugar. Solo cambia el nombre
del paquete: el programa sigue siendo `switchboard`, sigue teniendo `swb` como nombre corto y sigue
leyendo `~/.config/switchboard/config.toml`. Una instalación con cualquiera de los nombres
anteriores — `switchboard`, o el más reciente `switchboard-ai-tui` — la asume automáticamente
`dnf upgrade` o `zypper update`; apt necesita una vez
`sudo apt install switchboard-tui`, porque solo ejecuta el relevo cuando el paquete nuevo entra
en juego.

### Binarios de las versiones

Cada [versión](https://github.com/jagottsicher/switchboard/releases) incluye binarios listos para
Linux (amd64, arm64, ARMv7, ARMv6), macOS (amd64, arm64), FreeBSD (amd64, ARMv7), OpenBSD y
NetBSD (amd64, arm64). Descarga el archivo para tu plataforma, compruébalo y coloca el binario en
un directorio de tu `PATH`:

```sh
sha256sum -c --ignore-missing checksums.txt
tar xzf switchboard_*_linux_amd64.tar.gz
install -m 0755 switchboard ~/.local/bin/
```

Para actualizar, haz lo mismo con una versión más reciente.

### Desde el código fuente

```sh
go install github.com/jagottsicher/switchboard/cmd/switchboard@latest
```

El binario acaba en `$(go env GOPATH)/bin`, normalmente `~/go/bin`. Asegúrate de que ese
directorio está en tu `PATH`. Para instalarlo en otro lugar, como `~/.local/bin`, define `GOBIN`.
Para obtener el estado de desarrollo actual en lugar de la última versión, usa `@develop`:

```sh
GOBIN=~/.local/bin go install github.com/jagottsicher/switchboard/cmd/switchboard@develop
```

Ejecuta el mismo comando de nuevo para actualizar. `switchboard --version` muestra qué versión
tienes.

### Configurar los agentes

Instalar Switchboard no es el último paso. Un paquete se instala para toda la máquina, pero los
hooks y el comando de la línea de estado están en la configuración de cada usuario, así que cada
usuario los configura una vez en cada máquina donde se ejecutan agentes:

```sh
switchboard hooks install                  # Claude Code
switchboard hooks install --agent codex    # Codex, if you use it
```

Muestra lo que va a cambiar, pregunta antes y escribe una copia de seguridad. Sin esto, Switchboard
sigue listando tus sesiones y lee el estado de la pantalla, pero:

- la vista general no muestra límites de uso, porque vienen del comando de la línea de estado,
- los agentes no se despiertan cuando llega un mensaje para ellos,
- `restore` no puede reanudar la conversación exacta y recurre a la última del directorio,
- el estado es menos preciso; por ejemplo, un diálogo de permisos se detecta más tarde.

Para Claude Code, además define `CLAUDE_CODE_DISABLE_MOUSE=1` en la sección `env` de
`~/.claude/settings.json`, salvo que esa sección ya nombre la variable. De lo contrario, Claude Code
activa el seguimiento del ratón y lo vuelve a activar una y otra vez, y dentro de screen cada
movimiento del ratón llega entonces al agente como texto, por ejemplo `35;28;55M`. Los agentes que
inicia Switchboard reciben la variable de todos modos; el ajuste cubre los que inicias tú. `hooks
uninstall` la deja en su sitio. Los agentes que ya se están ejecutando la toman cuando los vuelves
a iniciar.

Vuelve a ejecutarlo después de mover Switchboard a otra ruta y siempre que estas funciones dejen de
funcionar: los hooks contienen la ruta absoluta del binario, y una herramienta que reescribe el
archivo de configuración puede eliminarlos. `switchboard hooks print` muestra lo que debe estar ahí.
Para otros hosts, `switchboard host install` configura los hooks por ti (consulta
[Varios hosts](#varios-hosts)).

### Nombre corto `swb`

`swb` es el nombre corto de Switchboard. Es el mismo programa: cada comando funciona igual con
ambos nombres, y la ayuda muestra el nombre que usaste. Los paquetes apt y rpm y Homebrew lo
crean. Los archivos comprimidos y `go install` no, así que ahí añades tú mismo el nombre corto,
como enlace junto al binario o como alias de la shell:

```sh
ln -s switchboard "$(dirname "$(command -v switchboard)")/swb"  # works in scripts and over ssh
alias swb=switchboard                                        # interactive shells only
```

El enlace sigue al binario, así que al actualizar Switchboard también se actualiza `swb`.

### Autocompletado con Tab

Tab completa toda la línea de comandos de `switchboard` y `swb` en bash, zsh y fish: comandos y
opciones, y los valores que existen en ese momento, cada uno con una breve descripción.

- **Sesiones** por nombre, por PID en cuanto escribes una cifra, o por una parte del nombre:
  `peek gate` encuentra `api-gateway`. Primero aparecen las que te esperan, y las sesiones de otros
  hosts se muestran como `HOST:NAME`.
- **Lo que encaja con el resto de la línea**: `team remove --from shop` ofrece los miembros de ese
  equipo, `unshare api --from` los invitados que la tienen, y `tell` los agentes a los que esta sesión
  puede escribir.
- **Las opciones de un diálogo abierto** tras `answer SESSION`, los mensajes tras `--reply`, las salas
  de chat, los archivos compartidos en el chat y los hosts de tu configuración y de `~/.ssh/config`.
- Donde solo tú conoces el texto, una indicación dice qué se espera. fish no puede mostrarla.

Los paquetes y Homebrew lo instalan; abre una terminal nueva después de la instalación. Si no, añade
una línea al archivo de inicio de tu shell:

```sh
eval "$(switchboard completion bash)"       # ~/.bashrc
eval "$(switchboard completion zsh)"        # ~/.zshrc
switchboard completion fish | source        # ~/.config/fish/config.fish
```

Tab solo lee: no cambia nada y nunca se conecta a otro host. Las sesiones de otros hosts son las que
la vista general o `list --on HOST` vieron por última vez, salvo que ya haya abierta una conexión ssh
con el host. `switchboard completion powershell` muestra un script para PowerShell, menos probado.

### Archivo de configuración

Switchboard funciona sin ninguna configuración. Sus ajustes van en
`~/.config/switchboard/config.toml` (o `$XDG_CONFIG_HOME/switchboard/config.toml`). La vista general
crea este archivo y su directorio la primera vez que se inicia, con todos los ajustes comentados como
ejemplo, así que solo tienes que quitar el `#` delante de lo que necesites. Nunca modifica un archivo
que ya existe. Los paquetes apt y rpm instalan el mismo archivo como
`/usr/share/doc/switchboard-tui/config.example.toml`, y los archivos comprimidos lo contienen como
`config.example.toml`. Un paquete no puede crear el archivo por sí mismo, porque se instala para toda
la máquina y no para un usuario.

## Inicio rápido

En la máquina que ejecuta tus agentes:

```sh
switchboard hooks install                                # agents report their status
switchboard new api -C ~/src/api -- your-agent --resume  # or use your existing sessions
switchboard                                              # open the overview
```

Se ofrecen hooks para Claude Code, Codex, Gemini CLI, Qwen Code y GitHub Copilot CLI; consulta
[Estado de los agentes](#estado-de-los-agentes). Sin hooks, Switchboard sigue reconociendo Claude
Code y Codex por sus pantallas, y otros agentes pueden informar mediante `switchboard notify`.

## Vista general interactiva

Ejecuta `switchboard` (o `swb`) sin comando para abrir la vista general. La parte superior lista los
agentes en tmux y todas las sesiones de screen de esta máquina y de los [hosts
configurados](#varios-hosts), mezcladas sin importar el host, con los agentes que esperan una
entrada arriba del todo, luego los que trabajan y los inactivos, y las sesiones de screen simples al
final. Dentro de cada uno de esos grupos, la que cambió más recientemente va primero: para un
agente, cuándo cambió de estado por última vez; para una sesión simple, cuándo cambió visiblemente
su pantalla por última vez. `overview.group_by_host`, en el [archivo de
configuración](#archivo-de-configuración), ordena por host en su lugar, como hacía Switchboard antes
de 0.12.1; `switchboard list` sigue el mismo ajuste.

Adjuntarse a mano a una sesión, ya sea una shell simple o un agente en pausa mientras trabajas en
otra cosa, y volver a separarse la trae de vuelta por encima de las sesiones ordinarias en
funcionamiento o inactivas, aunque nunca por encima de una que te está esperando ahora mismo: es
la única sesión usada más recientemente de esta manera. Una sesión usada así en algún momento
anterior, pero que ya no es la más reciente, se instala entre los agentes inactivos en lugar de
acumularse siempre arriba del todo o hundirse abajo con una a la que nadie se adjuntó nunca.
Adjuntarse de esta manera dentro de Switchboard siempre se nota al instante; adjuntarse fuera de
él, como un simple `screen -x`, solo se nota mientras una vista general o `switchboard serve`
está consultando esa sesión en ese momento, ver [Limitaciones conocidas](#limitaciones-conocidas).

La parte inferior muestra la pantalla de la sesión seleccionada con sus colores y la sigue en vivo.
Mientras la desplazas hacia atrás con `PgUp`, se detiene y sigue mostrando las mismas líneas, sin
colores, hasta que vuelves a bajar hasta el final o pulsas `esc`. Las líneas más anchas que la
vista, de una sesión que se ejecutó por última vez en una terminal más ancha, se ajustan en varias
filas. La línea de título de la vista muestra también los [límites de uso](#límites-de-uso) de la
cuenta del agente seleccionado. La lista ocupa como mucho dos quintos de la terminal y se desplaza
cuando hay más sesiones; el resto queda libre para la pantalla. La vista general se actualiza cada
dos segundos.

| Tecla | Acción |
|---|---|
| `↑`/`↓`, `k`/`j`, `g`/`G` | Seleccionar una sesión; `↑`/`↓` y `k`/`j` dan la vuelta en los extremos |
| `tab`/`shift+tab` | Saltar al siguiente o al anterior agente que te espera, en cualquier host |
| `enter` | Conectarse al panel o a la sesión; `Ctrl-b d` en tmux y `Ctrl-a d` en screen te devuelven a la vista general |
| `PgUp`/`PgDn` | Desplazar la pantalla de la sesión seleccionada hacia atrás en su scrollback y de nuevo hacia delante; `esc` vuelve a la pantalla en vivo |
| `s` | Escribir una línea y enviarla con Enter a la sesión seleccionada; una línea vacía envía solo Enter. Mientras el agente muestra un diálogo que Switchboard puede leer (los de Claude Code y Codex) no se envía nada, y el siguiente `s` vuelve a ofrecer la línea (`switchboard type` también se niega, salvo con `--force`) |
| `M` | Desactivar el seguimiento del ratón de la sesión seleccionada, o volver a activarlo (ver más abajo) |
| `h` | Mostrar el historial del agente seleccionado en lugar de su pantalla, y volver |
| `m` | Mostrar los mensajes que la sesión seleccionada envió y recibió, y volver |
| `i` | Escribir o cambiar en tu editor las instrucciones permanentes del equipo de la sesión seleccionada (consulta [Instrucciones de equipo](#instrucciones-de-equipo)) |
| `t` | Mostrar los equipos y cambiarlos: añadir o quitar miembros, crear, renombrar, recolorear o eliminar un equipo (consulta [Equipos en la vista general](#equipos-en-la-vista-general)) |
| `c` | Abrir el chat de la sesión seleccionada y escribir en él, junto a la pantalla o, en una terminal estrecha, en su lugar (consulta [Chat](#chat)) |
| `C` | Abrir un chat directo con una persona; `tab` elige la persona |
| `n` | Iniciar un agente nuevo: escribe su directorio, luego elige o edita su comando, y se inicia en el host de una sesión a la que se movió a propósito, o localmente si no se movió a ninguna (por ejemplo justo después de un reinicio, cuando la lista solo tiene sesiones remotas restauradas); `tab` completa el directorio; `up` y `down` eligen tmux o screen, luego el comando, y `ctrl+r` retoma una conversación |
| `N` | Iniciar una nueva sesión con una shell de inicio de sesión y sin agente, igual que `n` |
| `R` | Volver a iniciar las sesiones que se ejecutaban antes de que un host se reiniciara, tras confirmar con `y`; `f` las olvida en su lugar (consulta [Restauración tras un reinicio](#restauración-tras-un-reinicio)) |
| `x` | Reiniciar el agente elegido en su sesión y en la misma conversación, tras preguntar; `a` en lugar de `y` toma todos los agentes inactivos del host |
| `I` | Leer y responder las invitaciones a equipos de otros hosts; aparece mientras haya una pendiente |
| `1`–`9` | Responder al diálogo de un agente en espera con esa opción, tras confirmar su etiqueta con `y`, o con `t` para añadir un texto |
| `/` | Filtrar por nombre de sesión, estado, directorio o mensaje; `esc` borra el filtro |
| `a` | Mostrar solo los agentes, o todas las sesiones |
| `r` | Actualizar ahora (la ayuda de teclas no lo muestra, la vista general se actualiza sola) |
| `q` | Salir |

La ayuda de teclas muestra `1-N answer` cuando la sesión seleccionada espera en un diálogo cuyas
opciones se han podido leer. Tras un dígito, Switchboard vuelve a leer el diálogo y pregunta, por
ejemplo, `Answer 41207.billing-api with y, t adds text (other key cancels): 3 "No"`. Solo `y`
envía la opción. Justo antes de enviarla, la pantalla se lee una vez más y, si ya no muestra el
mismo diálogo, no se envía nada.

`t` pide un texto que acompaña a la opción:

- Tras "No" en un diálogo de permisos, el texto le dice al agente qué hacer en su lugar.
  Switchboard envía la opción, espera hasta que el agente muestra su línea de entrada vacía y
  luego escribe el texto como el siguiente prompt. Si en la línea de entrada hay texto que dejaste
  sin enviar, el texto no se escribe, para que ambos no salgan como un solo prompt; Switchboard te
  lo indica.
- "Type something." en una pregunta abre un campo de texto en el diálogo. Switchboard escribe el
  texto solo cuando la pantalla muestra la misma pregunta con la selección en esa opción, y pulsa
  Enter solo cuando el campo muestra el texto tal como se escribió. Para esta opción, `y` también
  pide el texto.

Nunca se escribe texto mientras un diálogo pueda tomarlo como una opción. Si el agente no está
listo a tiempo, o el campo muestra otra cosa, Switchboard se detiene y te lo indica; conéctate para
comprobarlo.

**Subir un archivo.** Una ruta a un archivo existente —soltada en la terminal, pegada del
portapapeles, o simplemente parte de la línea que escribes con `s` o `switchboard type`— se sube
al directorio de trabajo de la sesión seleccionada antes de enviarse, y la ruta en el texto se
sustituye por la ruta subida; soltarlo directamente sobre la lista, sin abrir `s`, lo sube al
instante sin escribir ni enviar nada. Funciona con cualquier archivo, no solo imágenes, sea cual
sea el escape o las comillas que añada tu terminal, y también con una ruta de Windows copiada en
el lado Windows de una instalación de WSL (tal como aparece en el portapapeles, con o sin
comillas: `"C:\Users\...\x.png"`). Un archivo que ya exista en el destino nunca se sobrescribe; a
un nombre repetido se le añade un número. El pie de página muestra «drop/paste a path to upload»
cuando esto se aplica. Solo sube el archivo a una sesión **remota**, alcanzada a través de la
propia conexión de Switchboard con ese host —el caso normal cuando hay un host configurado
seleccionado—. Una sesión local ya tiene una ruta válida, así que ahí no se sube nada; y una
sesión a la que llegas conectándote tú mismo a la otra máquina y arrancando Switchboard allí solo
ve sus propios archivos, no los de la máquina desde la que escribiste o soltaste. El archivo
subido queda como un archivo sin seguimiento en un árbol de trabajo de git; un agente que más
tarde ejecute algo como `git add -A` ahí puede incluirlo en un commit sin querer. Esto también
afecta a una ruta que resulte ser válida también en el host remoto —el mismo repositorio clonado
en el mismo sitio en ambas máquinas, por ejemplo—: entonces se sube la copia local y el mensaje
apunta a esa en vez de a la que ya hay allí; `switchboard type --no-upload` escribe el texto
exactamente como está, sin reescribir ninguna ruta.

`h` alterna la parte inferior entre la pantalla de la sesión seleccionada y su historial, que
`switchboard history` también imprime:

```
14:02:11      working    1m32s  Read, Bash ×2, Edit
14:03:43      waiting      12s  Permission requested: Bash
14:03:55      working    2m10s  Bash, Edit
14:06:05      idle       4m06s+
```

Cada línea es un tramo de tiempo en un estado, con su inicio, cuánto duró (`+` mientras dura) y
las herramientas que usó el agente o lo que preguntó. El historial procede de los eventos que
informan los hooks y `notify`, así que los cambios que no envían ningún evento de hook, como una
interrupción con Esc, no aparecen en él. Abarca los últimos 2000 eventos de la sesión; el registro
de eventos se elimina cuando termina la sesión.

Un programa en una sesión puede activar el seguimiento del ratón. screen lo conserva para la sesión y lo
activa en tu terminal cada vez que te conectas. Si el programa termina o se cae sin desactivarlo, cada
movimiento del ratón aparece allí como texto, por ejemplo `35;28;55M`. `M` lo desactiva desde fuera, sin
enviar nada al programa, y lo vuelve a activar si la pulsas otra vez. Claude Code activa el seguimiento del ratón por sí
mismo y lo vuelve a activar mientras se ejecuta, y screen 4 convierte sus informes de ratón en ese
texto. Por eso, los agentes que inicia Switchboard reciben `CLAUDE_CODE_DISABLE_MOUSE=1`, salvo que
el comando o `-e` ya definan la variable. Para un agente iniciado de otra forma, `M` no puede
mantener el seguimiento desactivado: `switchboard hooks install` define la variable en
`~/.claude/settings.json` (consulta [Configurar los agentes](#configurar-los-agentes)), y el agente
necesita reiniciarse para tomarla. Cuando `M` desactiva el ratón de un agente así, la línea de
estado lo indica.

`n` y `N` proponen el directorio en el que se inició la vista general; en otro host, el directorio
padre del agente seleccionado allí, o el directorio personal. `tab` completa el directorio en ese
host como lo hace una shell: solo se ofrecen directorios, los ocultos cuando el nombre empieza por
un punto, y cuando coinciden varios, un segundo `tab` los lista. La nueva sesión se nombra según el
directorio y lo que se ejecuta en ella: el programa del comando para un agente, `sh` para una shell.
En `~/src/billing.api`, `n` inicia `billing-api-claude` y `N` inicia `billing-api-sh`; un nombre que
ya está ocupado recibe un número, como en `billing-api-claude-2`. Una sesión de agente ejecuta el
comando a través de la shell de inicio de sesión de su host. Ese no es del todo el `PATH` de una
terminal interactiva: una shell de inicio de sesión lee `/etc/profile` y `~/.profile` (o
`~/.bash_profile`), no `~/.bashrc`, así que Switchboard añade el directorio del agente cuando lo
encuentra en su propio `PATH` o donde instaladores como `npm` y `nvm` ponen los programas. Cuando el agente termina, por ejemplo con
`/exit`, la sesión no termina con él: pregunta `Close this session? [y/N]`. `y` la cierra;
cualquier otra respuesta, también `Enter` o `Ctrl-C`, la mantiene abierta con una shell de inicio
de sesión en el mismo directorio, y el agente aparece como `exited`. Si el comando falló, la sesión
muestra primero su código de salida, para que el problema se vea y se pueda corregir ahí mismo, por ejemplo poniendo una ruta
absoluta en la configuración (ver más abajo) o haciendo que `~/.profile` cargue `~/.bashrc`.
`switchboard new` y `restore` inician sus sesiones de la misma manera. La
nueva ventana recibe el tamaño de la terminal en la que se ejecuta la vista general, en lugar de los
80×24 que screen da a una sesión desconectada, para que se muestre completa en la vista general y
llene la terminal cuando te conectes. `switchboard new` hace lo mismo cuando se ejecuta en una
terminal. La nueva sesión se selecciona en cuanto aparece; si "agents only" (`a`) o el filtro la
ocultarían, la vista general los desactiva y lo indica. `~` representa el directorio personal en
ese host.

Mientras `n` o `N` pregunta por el directorio, `up` y `down` eligen entre tmux y screen, si ambos
están instalados; lo que cambian las flechas aparece en color. Al principio es tmux, después el
último que usaste en ese host. Después del directorio, `n` pregunta por el comando del agente. Aquí
`up` y `down` eligen el agente, y `ctrl+r` cambia su comando entre empezar de nuevo y retomar una
conversación anterior, como `claude` y `claude --resume`. Puedes editar la línea antes de pulsar
`enter`, para añadir flags o poner variables de entorno delante. `esc` vuelve al directorio. El
siguiente agente arranca con la última elección que hiciste, y `ctrl+r` vuelve a estar desactivado.
Para ofrecer otros comandos, define uno en el archivo de configuración, o varios como perfiles, cada
uno con sus propios flags y variables de entorno:

```toml
[start]
command = "claude --resume"   # offered first, instead of claude

[[start.profile]]             # with profiles, these are offered first, in this order
name = "new"
command = "claude"

[[start.profile]]
name = "resume proxied"
command = "claude --resume"
proxied = true                # through the proxy, see below

[[start.profile]]
command = "aider --model sonnet"
env = { NAME = "value" }      # any other environment variables
```

Después vienen los demás agentes instalados en ese host: Codex, Gemini CLI, Qwen Code, GitHub
Copilot CLI, opencode y aider. Aparecen tras tus propios comandos, salvo que uno de ellos inicie el
mismo agente. `ctrl+r` funciona con todos menos opencode. Codex se ofrece con `--no-daemon`: desde
la versión 0.157, sus sesiones comparten si no un servidor en segundo plano, que conserva el entorno
de la sesión que lo inició. Switchboard ignora lo que informan los hooks de ese servidor, porque
puede pertenecer a cualquiera de sus sesiones, y se guía por la pantalla. Con `--no-daemon`, la
sesión no tiene `codex agents` ni control remoto.

**Agentes a través de un proxy (proxied).** Un agente así es Claude Code con `ANTHROPIC_BASE_URL`
definido, de modo que envía sus peticiones a otra dirección: normalmente el proxy headroom, que
recorta el contexto. Todos
los perfiles con `proxied = true` comparten una dirección:

```toml
[start]
proxy = "http://127.0.0.1:8787"   # the default
```

Cuando cambie el proxy, pulsa `ctrl+p` mientras `n` pregunta por el comando y escribe la nueva URL.
`enter` la pone en la línea de comandos y la guarda como `proxy` en el archivo de configuración, por
lo que también vale para los siguientes agentes; así, un comando sin proxy pasa a tener uno. Una vez
definido `proxy`, `n` ofrece también `claude` con el proxy, salvo que hayas
definido un comando o perfiles propios. Un perfil que define `ANTHROPIC_BASE_URL` en su `env` conserva
su propia dirección, y `ctrl+p` la cambia solo para ese inicio. La dirección se usa en el host en el
que se ejecuta el agente, así que `127.0.0.1` se refiere a ese host. Los agentes que ya están en
marcha conservan la dirección con la que se iniciaron. Las variables de entorno llegan al comando a
través de `env`, así que funcionan con cualquier shell de inicio de sesión, también en hosts remotos.

**Un proxy en otra máquina.** Si `proxy` no es una dirección de loopback como `127.0.0.1` o
`localhost`, se considera un proxy [headroom](https://github.com/headroomlabs-ai/headroom) con token
(`HEADROOM_PROXY_TOKEN` en el servidor). Guarda el mismo token en `~/.config/headroom/proxy-token` en
cada máquina que ejecute agentes, legible solo para ti:

```sh
mkdir -p ~/.config/headroom
(umask 077; cat > ~/.config/headroom/proxy-token)   # paste the token, enter, Ctrl-D
```

Switchboard inicia entonces con cada agente un pequeño relé en la interfaz de loopback, que solo
funciona mientras lo hace el agente. Añade el token a las peticiones del agente y del servidor MCP de
headroom, así que el token nunca aparece en una línea de comandos, en el entorno del agente ni en los
archivos de Switchboard. Sin el archivo del token no se inicia ningún agente, y una dirección que no
responda como headroom nunca recibe el token. Con `http://`, el token y las credenciales del agente
cruzan la red sin cifrar: úsalo solo en una red de confianza; si no, usa `https://` o una VPN como
WireGuard. Para cualquier otro servicio, como DeepSeek o una pasarela, define `ANTHROPIC_BASE_URL` en
el `env` de un perfil en lugar de `proxied`; nunca recibe el token.

**Codex y otros proxies.** Cada agente recibe la dirección en la variable que lee: Claude Code en
`ANTHROPIC_BASE_URL`, Codex y Qwen Code en `OPENAI_BASE_URL` con `/v1`, Gemini CLI en
`GOOGLE_GEMINI_BASE_URL`. Una vez definido `proxy` o `codex_proxy`, `n` ofrece también Codex con proxy, y
`ctrl+p` en su línea cambia solo su propia dirección. Funciona cualquier otro proxy o pasarela, también
si quiere su token en una cabecera propia:

```toml
[start]
proxy = "https://gateway.example.org"
codex_proxy = "https://gateway.example.org/openai/v1"    # default: proxy with /v1
proxy_token_header = "x-litellm-api-key"                 # default: the one of headroom
proxy_token_file = "~/.config/switchboard/proxy-token"   # default: ~/.config/headroom/proxy-token
```

Con `proxy_token_header`, Switchboard envía el token a tu dirección sin comprobar que allí responda
headroom, también en esta máquina. Codex ignora `OPENAI_BASE_URL`; Switchboard la lee de la línea de
comandos y la pasa en un perfil de Codex, que elimina al terminar la sesión (Codex 0.134 o posterior). Lo
que cambies en una sesión así, por ejemplo el modelo, queda en el perfil con el que empezaste, o en
`~/.codex/switchboard.config.toml`. Las credenciales de Codex van a esa dirección, así que usa solo un
proxy de confianza. Para aider, opencode y GitHub Copilot CLI, que conocen muchos servicios, define sus
propias variables en el `env` de un perfil. Gemini CLI solo sigue la dirección con una clave de API, no
con un inicio de sesión de Google, y lo que `/auth` guardó en Qwen Code tiene prioridad sobre la
variable. Los ajustes del token se leen en la máquina donde se ejecuta el agente, y un token sirve para
ambas direcciones. Una pasarela configurada como proveedor en Codex no necesita
nada aquí: iníciala con `codex --profile NAME`.

**Colores.** Un hardcopy de screen contiene solo texto. Para mostrar una pantalla con sus colores,
Switchboard conecta por un momento un display invisible a la sesión: screen dibuja la ventana para
él, Switchboard lo graba, se vuelve a desconectar y muestra el resultado. El display recibe
exactamente el tamaño de la ventana, así que el agente no ve ningún cambio de tamaño; la sesión
aparece como conectada durante una fracción de segundo. Si eso no funciona, la vista general
muestra solo el texto. Para desactivarlo:

```toml
[overview]
colors = false
```

Por ssh, inicia la vista general con `ssh -t host switchboard`; sin terminal termina con un error.
Un comando pasado a ssh se ejecuta sin la configuración de tu shell interactiva, así que los
alias no se aplican ahí y el binario tiene que estar en el `PATH` de una shell no interactiva, o
lo llamas con su ruta completa.

### Git

Cuando el directorio de una sesión está en un repositorio git, la columna `GIT` muestra su estado,
por ejemplo `feature/rounding ↑2 ~3 !1`:

| Marca | Significado |
|---|---|
| branch | la rama activa, o `@` y el commit cuando HEAD está desacoplado |
| `↑2` `↓1` | commits de adelanto y de retraso respecto a la rama upstream |
| `+1` `~3` `=1` `?2` | rutas en staging, modificadas, con conflicto de merge y sin seguimiento |
| `!1` | archivos que un agente de otro clon del mismo repositorio también ha modificado |
| `git?` | git no respondió en dos segundos |

El directorio es el que el agente comunicó mediante sus hooks o, si no, el último que Switchboard
vio para la sesión. La línea de título de la sesión seleccionada nombra al otro agente y los
archivos, por ejemplo `! Money.java also changed in payment-gateway`, y muestra el upstream cuando
no es la rama del mismo nombre en `origin`. Los archivos modificados son los que difieren del
upstream: los que no están confirmados y los de commits que aún no se han enviado. Los clones cuentan
como el mismo repositorio cuando coinciden sus URL de `origin`, estén escritas para ssh o https; sin
`origin`, solo cuentan los worktrees de un mismo repositorio en la misma máquina. Dos agentes en el
mismo árbol de trabajo no se comparan, ya que comparten sus cambios de todos modos.

Switchboard lee git como máximo cada diez segundos por directorio, nunca hace fetch y nunca toma el
bloqueo del índice, así que no estorba a los agentes. La columna se omite cuando el terminal es
demasiado estrecho para ella. `switchboard list` muestra el mismo estado en una columna `GIT`, y
`list --json` lo incluye completo. Los invitados ven la rama y los contadores, pero no qué archivos
han cambiado ni dónde está el repositorio.

## Comandos

```sh
switchboard list [-a] [--json] [--all|--on HOST]  # sessions with agent status; -a: agents only
switchboard peek SESSION [-n 40] [-w WINDOW]    # show the last lines without attaching
switchboard type SESSION "text" [--no-enter] [--no-upload]    # type text and press Enter; "-" reads stdin
switchboard tell SESSION "text" [--file F]      # send a message to the inbox of an agent
switchboard tell --team TEAM "text" [--file F]  # the same to all running members of a team
switchboard answer SESSION [CHOICE] [-t TEXT]   # pick a dialog choice by its label, e.g. "No"
switchboard attach SESSION                      # detach again with Ctrl-b d in tmux, Ctrl-a d in screen
switchboard history SESSION [-n 20]             # when the agent worked, waited and was idle
switchboard new NAME [-C DIR] [-e N=V] -- CMD   # start an agent in a new detached session
switchboard restore [NAME...] [-n] [--forget]   # start the sessions again that ran before a restart
switchboard restart [SESSION...] [--all] [-n]   # start agents again in their sessions
switchboard notify [--status S] [--limit W=P] "text"  # report status, message, usage limits
switchboard notifications test                  # send a test alert to the configured channels
switchboard hooks print|install|uninstall       # manage the agent hooks
switchboard host check                          # check the configured hosts
switchboard host install HOST                   # install switchboard and its hooks on a host
switchboard team create TEAM SESSION...         # a team of agents that see each other and talk
switchboard team add SESSION... --to TEAM       # more members; remove SESSION... --from TEAM takes them out
switchboard team [list|rename|delete]           # show the teams, rename or delete one
switchboard team instructions edit TEAM         # standing instructions for all members; also show, set, add, clear
switchboard team invite HOST:SESSION --to TEAM  # invite an agent of another host; its user decides
switchboard team [invitations|review|leave]     # invitations from other hosts
switchboard talk [inbox|log|pause|resume|relay|relay-key]  # messages between agents and hosts
switchboard mcp [install|uninstall]             # the tools for agents that talk; set up for an agent
switchboard guest [add|remove|list|log]         # manage guests, see who is connected and what they did
switchboard share SESSION --with GUEST [--allow A]  # share sessions with guests: view, send or attach
switchboard unshare SESSION --from GUEST        # take a share back; --all takes it back from everyone
switchboard serve --ssh [--listen ADDR]         # run the SSH server for guests
switchboard chat [ROOM] [-n 50]                 # chat rooms with unread counts, or one room
switchboard chat post ROOM "text"               # write in a chat room; "-" reads stdin
switchboard chat send-file ROOM PATH            # share a file of up to 25 MB in a chat room
switchboard chat save ID [DEST]                 # save a file shared in the chat
switchboard chat hide ROOM                      # hide the messages of a room from yourself
switchboard chat wipe ROOM [--yes]              # remove the messages and files of a room for everyone
switchboard chat who ROOM                       # who may read a room
switchboard completion bash|zsh|fish|powershell  # the script for Tab, unless a package installed it
```

`SESSION` es el ID completo de screen (`12345.name`), el PID o un nombre de sesión único. Para una
sesión en un host configurado, antepón el nombre del host: `HOST:SESSION`. `peek`, `type` y
`answer` usan la ventana que indicó un agente, salvo que se dé `-w`.

`answer` sin opción imprime la pregunta y las opciones del diálogo. Con una opción, elige la que
tiene exactamente esa etiqueta, sin distinguir mayúsculas y minúsculas, y envía su dígito sin
Enter. No se aceptan números: el agente actúa de inmediato ante un dígito, y los números varían
entre diálogos. Una etiqueta que no se ofrece no envía nada. La opción va al diálogo que está
abierto en ese momento, que puede ser uno más reciente que el que listaste; la salida indica su
pregunta. `--text` añade un texto como hace `t` en la vista general, por ejemplo
`switchboard answer api No --text "Run the tests first"`.

`list` ordena primero las sesiones que requieren atención. El estado de un agente es uno de:

| Estado | Significado |
|---|---|
| `waiting` | El agente necesita una entrada o una decisión sobre un permiso. |
| `working` | El agente está ocupado. |
| `idle` | El agente ha terminado su turno. |
| `exited` | La sesión del agente ha terminado. |
| `unknown` | La sesión está marcada como agente, pero aún no se ha informado de nada, o hay uno de sus menús abierto. |

Los comandos terminan con uno de estos códigos de salida, para que los scripts puedan distinguir los casos:

| Estado | Significado |
|---|---|
| `0` | Todo ha funcionado. |
| `1` | El comando ha fallado. |
| `2` | Argumentos u opciones incorrectos. |
| `3` | No se ha podido conectar con un host. |
| `4` | Se ha hecho parte del trabajo y el resto ha fallado, como indican los mensajes en stderr; por ejemplo, `list --all` ha mostrado los hosts que respondieron, o `tell --team` solo ha llegado a algunos miembros. |

Los comandos que llaman los agentes, `hook`, `statusline` y `mcp`, mantienen sus propios códigos, ya que un agente
interpreta algunos de ellos como una decisión.

## Estado de los agentes

Switchboard combina tres fuentes: hooks que el agente ejecuta en sus eventos, mensajes enviados con
`switchboard notify` y la pantalla visible de cada sesión.

### Hooks

Cada hook llama a `switchboard hook`, que guarda el evento para el panel de tmux o la sesión de
screen en que se ejecuta (tomado de `$TMUX` y `$TMUX_PANE`, o de `$STY` y `$WINDOW`). El hook solo
imprime las [instrucciones de los equipos de la sesión](#instrucciones-de-equipo), siempre termina
con el estado 0 y no espera a tmux ni a screen, así que no puede bloquear ni ralentizar al agente.
Los problemas se registran en `hook.log` en el directorio de estado (`$XDG_STATE_HOME/switchboard`,
por defecto `~/.local/state/switchboard`).

Se ofrecen hooks para Claude Code, Codex, Gemini CLI, Qwen Code y GitHub Copilot CLI, y aider
informa mediante su comando de notificación (consulta [Otros agentes](#otros-agentes)). Para
Claude Code, ejecuta esto en cada máquina donde se ejecuten tus agentes:

```sh
switchboard hooks install
```

Muestra lo que va a cambiar, pide confirmación, escribe una copia de seguridad y fusiona los hooks
en la configuración de usuario (`~/.claude/settings.json`, o `$CLAUDE_CONFIG_DIR/settings.json`).
Los hooks y ajustes existentes se quedan como están; ejecutarlo de nuevo sustituye las entradas
antiguas de Switchboard en lugar de añadir duplicados. Si la configuración cambia mientras
pregunta, por ejemplo porque el agente la escribió, no escribe nada y te pide que lo ejecutes de
nuevo. `--command` establece otro comando de hook; debe ejecutar `switchboard` o `swb` con el
argumento `hook`, para que las ejecuciones posteriores reconozcan las entradas. Usa
`switchboard hooks print` para ver la configuración sin cambiar nada, y `switchboard hooks
uninstall` para eliminarla. Los agentes en ejecución suelen recoger el cambio por sí solos; si no,
reinícialos.

### Otros agentes

`--agent` elige otro agente para `hooks print`, `hooks install` y `hooks uninstall`:

| Agente | Comando | Dónde van los hooks | Qué informa |
|---|---|---|---|
| Codex | `switchboard hooks install --agent codex` | `~/.codex/hooks.json` (o `$CODEX_HOME/hooks.json`) | trabajando, esperando aprobación, inactivo tras un turno o una interrupción, terminado |
| Gemini CLI | `switchboard hooks install --agent gemini` | `~/.gemini/settings.json` | trabajando, esperando aprobación (su notificación `ToolPermission`), inactivo tras un turno, terminado |
| Qwen Code | `switchboard hooks install --agent qwen` | `~/.qwen/settings.json` | trabajando, esperando aprobación, inactivo tras un turno, terminado, errores |
| GitHub Copilot CLI | `switchboard hooks install --agent copilot` | un archivo propio, `~/.copilot/hooks/switchboard.json` (o bajo `$COPILOT_HOME`) | trabajando, esperando aprobación, inactivo tras un turno, terminado, errores |
| aider | `switchboard hooks print --agent aider` | dos líneas para `~/.aider.conf.yml`, que añades tú mismo | inactivo cuando espera tu entrada |

Codex ejecuta los hooks nuevos o modificados solo cuando confías en ellos: lo pregunta en su siguiente
inicio, o abre `/hooks` en Codex. Hace falta de nuevo cada vez que `hooks install` los haya cambiado, por
ejemplo tras una actualización de Switchboard. Solo informan desde sesiones que se ejecutan con
`--no-daemon`, como las inicia `n`. Para iniciar Codex así también a mano, cierra todas sus sesiones y
ejecuta `codex features disable daemon_auto_start && codex app-server daemon stop`.
Un agente que inicia otro agente, por ejemplo con `codex exec`, no informa por la sesión de este. La
confianza que das en una sesión detrás de un proxy vale solo para esas sesiones; dada en cualquier otra,
vale para todas. Codex ejecuta sus hooks mediante
`$SHELL -lc`, así que tu perfil de inicio de sesión no debe imprimir nada y debería arrancar rápido.
aider no tiene hooks, solo un comando que ejecuta cuando espera una entrada, así que Switchboard
solo se entera de que está inactivo; no ve a aider trabajando ni pidiendo confirmación. Codex
también informa de sus límites de uso (consulta [Límites de uso](#límites-de-uso)). La detección del
estado por pantalla y la respuesta a diálogos por etiqueta funcionan con Claude Code y Codex; para
los demás agentes, conéctate o usa `type`. Codex se ha probado en ejecución con la versión 0.180. La
integración con Gemini CLI, Qwen Code, GitHub Copilot CLI y aider sigue su documentación y todavía
no se ha probado con cada uno de ellos en ejecución.

Los agentes que ejecutan otros modelos a través de Claude Code no necesitan nada más. DeepSeek, por
ejemplo, documenta cómo ejecutar sus modelos en Claude Code definiendo `ANTHROPIC_BASE_URL` y
`ANTHROPIC_AUTH_TOKEN`; iniciado así, el agente es Claude Code e informa mediante sus hooks como
cualquier otro. Pasa las variables solo a esa sesión con `-e` en lugar de ponerlas en la
configuración de usuario, lo que cambiaría todas las sesiones:

```sh
switchboard new ds -C ~/src/api -e ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic \
  -e ANTHROPIC_AUTH_TOKEN="$DEEPSEEK_API_KEY" -- claude
```

Una sesión así no muestra límites de uso, porque Claude Code solo los informa para cuentas de
suscripción.

### Límites de uso

`hooks install` también convierte `switchboard statusline` en el comando de línea de estado del
agente. El agente lo ejecuta cada vez que se redibuja su línea de estado y le pasa el consumo de los
límites de uso de la cuenta: la ventana de cinco horas y la ventana semanal, en porcentaje, con la
hora a la que se reinicia cada una. Switchboard los guarda para la sesión, y la vista general los
muestra en la línea de título de la vista de la sesión como una barra de cinco celdas de ancho
seguida del porcentaje, por ejemplo `· 5h ██▏ 42% · 7d ████▏ 83%`. Cada bloque completo representa
un 20 %, y un bloque parcial muestra el resto con precisión de un octavo de celda, redondeado hacia
abajo, así que una barra nunca muestra más de lo consumido. A partir del 80 % una barra se muestra
en naranja, a partir del 90 % en rojo. Una ventana que se ha reiniciado desde que el agente la
informó se omite.

Si ya tienes un comando de línea de estado, sigue ejecutándose: Switchboard lo ejecuta con la misma
entrada y deja pasar su salida, y `hooks uninstall` lo restaura. Sin uno, la línea de estado del
agente queda vacía.

El agente informa de los límites solo para cuentas de suscripción, no para claves de API, y solo
después de su primera respuesta en una sesión. Un `statusLine` en la configuración propia de un
proyecto tiene prioridad sobre la configuración de usuario que cambia `hooks install`.

Los límites pertenecen a la cuenta, no a la sesión. Switchboard conserva el último informe de cada
cuenta en `accounts/` dentro del directorio de estado, y todas las sesiones de esa cuenta lo
muestran, también una que lleve horas inactiva. Una cuenta es el directorio de configuración del
agente en un host: `$CLAUDE_CONFIG_DIR` o `~/.claude`. Un agente solo conoce valores nuevos a
partir de sus propias peticiones, así que Switchboard no los solicita y no gasta tokens. Cuando
ninguna sesión de la cuenta ha trabajado durante más de diez minutos, la línea de título indica la
antigüedad de los valores, por ejemplo `· 2h old`.

Codex no tiene comando de línea de estado, pero escribe los límites de la cuenta en su registro de
sesión después de cada respuesta. Los hooks de Codex leen el final de ese registro y los guardan
para la cuenta `$CODEX_HOME` o `~/.codex`. Cualquier otro agente o script informa de sus límites
con `notify`:

```sh
switchboard notify --account myagent --limit 5h=42 --limit 7d=83@1764500000
```

`--limit` recibe la ventana, el porcentaje y, opcionalmente, la hora de reinicio como tiempo Unix
o RFC 3339. Sin `--account`, los límites solo se aplican a la propia sesión.

### notify

Otros agentes y scripts informan de su estado con `switchboard notify`, ejecutado dentro de su panel
o sesión:

```sh
switchboard notify --status waiting "Need a decision on the schema"
switchboard notify --status idle "Build finished"
```

### Estado a partir de la pantalla

`list` y la vista general también leen la pantalla visible de cada sesión y reconocen las pantallas
de Claude Code y Codex: trabajando (el pie ofrece interrumpir con Esc), esperando (un diálogo de
permiso, de pregunta o de confianza) e inactivo (la línea de entrada). Para un agente en espera, la
pregunta del diálogo se convierte en el mensaje.

Esto cubre lo que los hooks no pueden informar: tras una interrupción con Esc o un permiso
denegado, el agente no envía ningún evento más, pero la pantalla vuelve a mostrar la línea de
entrada. También encuentra agentes en sesiones que no tienen hooks y no se iniciaron con
`switchboard new`. Mientras uno de los menús del agente está abierto, como `/config` o `/model`, el
estado es desconocido, porque esos menús se pueden abrir mientras el agente trabaja.

Un evento de hook de menos de cinco segundos de antigüedad tiene prioridad sobre la pantalla, porque
la pantalla va con retraso; pasado ese tiempo, gana una pantalla reconocida. Si la pantalla no se
reconoce, se mantiene el estado de los hooks y de `notify`. El reconocimiento solo usa texto plano
en las últimas líneas y se probó con Claude Code 2.1 y Codex 0.180; otras versiones pueden requerir
ajustes.

## Restauración tras un reinicio

Las sesiones de tmux y screen terminan cuando la máquina se reinicia, y las de tmux también cuando
termina su servidor. Switchboard recuerda los agentes en tmux y todas las sesiones de screen de cada
host siempre que las lista: en la vista general, con `list` o para una vista general en otra
máquina. Los hooks de un agente también mantienen su entrada al día. De cada sesión, Switchboard
guarda el nombre, el directorio y lo que se ejecuta en su ventana principal, leído de los procesos
de la sesión: un comando que se ejecuta allí directamente, o el trabajo en primer plano de la shell
de la ventana. Esto funciona igual para las sesiones que inició Switchboard y para las iniciadas a
mano.

Cuando Switchboard detecta que la máquina o el servidor de tmux se ha reiniciado desde entonces, las
sesiones que faltan pasan a ser restaurables. Una sesión que termina mientras la máquina sigue en
marcha se cerró a propósito y se olvida, y una cuyo nombre vuelve a ejecutarse ha vuelto; los
nombres que screen da por defecto, como `pts-0.host`, no cuentan, porque el siguiente screen en esa
terminal recibe el mismo nombre. La vista general ofrece entonces `R restore N` en su ayuda de
teclas; en la línea de comandos, `switchboard restore` hace lo mismo:

```sh
switchboard restore -n                 # show what would be started
switchboard restore                    # start all of them
switchboard restore api-claude         # start one
switchboard restore --all              # on this machine and all configured hosts
switchboard restore --forget           # forget them instead
```

Cada sesión recibe su antiguo nombre y directorio, y un agente de tmux su antigua sesión de tmux. En
un nombre que screen no acepta para una sesión nueva, como `pts-0.host`, los puntos se sustituyen:
`pts-0-host`. Las sesiones sin agente se inician primero, para que un proxy o servidor que usan los
agentes ya esté en marcha antes que ellos:

- Un agente retoma su conversación. Claude Code se inicia con `--resume` y el ID de sesión que
  informaron sus hooks, o con `--continue` si no lo hay. Codex se inicia con `codex resume` y su ID
  de sesión, o con `codex resume --last`, y con `-C .`, para que no pregunte por el directorio.
  Qwen Code se inicia como Claude Code, GitHub Copilot CLI con `--resume=` y el ID de sesión, o con
  `--continue`. Un prompt con el que se inició el agente se omite, para que no reciba de nuevo su
  primera tarea. Los demás agentes se inician con su comando tal como
  era.
- Cualquier otra sesión recibe una shell de inicio de sesión, en la que se escribe con Enter el
  comando que se ejecutaba en ella, para que se ejecute como antes y la shell siga ahí cuando
  termine. Una sesión que solo ejecutaba una shell recibe la shell. Si el antiguo directorio ya no
  existe, la sesión se inicia en el directorio personal y el comando se escribe sin Enter, para que
  lo revises primero. Lo mismo ocurre donde no hay `/proc`, como en macOS: `ps` muestra los
  argumentos de un comando sin sus comillas, así que la línea puede diferir de la que se ejecutó.

Un agente iniciado desde la vista general o con `new` se reinicia con exactamente la línea de
comandos con la que se inició, incluidas sus variables de entorno. Para una sesión iniciada de otra
manera, Switchboard solo ve la línea de comandos del proceso; las variables definidas delante del
comando no forman parte de ella.

### Reiniciar agentes

Tras actualizar un agente o Switchboard, los agentes en marcha siguen usando la versión anterior.
`x` en la vista general y `switchboard restart` los reinician en su sitio:

```sh
switchboard restart api-claude       # ends the agent and starts it again, after asking
switchboard restart --all -n         # show for every agent how it would be started
switchboard restart --all            # every idle agent of this machine, one after the other
switchboard restart --on agents      # every idle agent of a configured host
```

El agente conserva su sesión, sus equipos y sus mensajes, y continúa la conversación en la que está.
Recibe los argumentos, las variables de entorno, el proxy y el directorio con los que se inició,
también si lo iniciaste a mano, y Claude Code el modo de permisos que muestra. Lo que solo se ajustó
dentro del agente, como el modelo o los permisos de Codex, puede volver a su valor predeterminado.

Los agentes que trabajan, esperan una respuesta, ejecutan algo en segundo plano o tienen texto sin
enviar en la línea de entrada no se tocan; `--force` los reinicia también. Switchboard nunca
reinicia el agente desde el que se llama, uno cuya conversación no conoce ni uno que se ejecuta sin
shell, porque su sesión se cerraría. En macOS y los BSD solo funciona con agentes que inició
Switchboard: el sistema no revela cómo se iniciaron los demás.

Si enviaste la conversación de Claude Code al segundo plano, el agente de la sesión aún tiene su estado
anterior. No se toca mientras se ejecuta la tarea en segundo plano, tampoco con `--force`; termínala
con el comando `claude stop` que se muestra y el reinicio continuará la conversación más reciente.

## Notificaciones

Switchboard puede avisarte cuando un agente empieza a esperarte o cuando ha terminado su turno. No
avisa de nada hasta que lo configuras en la sección `[notify]` de
`~/.config/switchboard/config.toml`:

```toml
[notify]
on = ["waiting", "done"]              # which changes alert; this is the default
delay = "10s"                         # the default; see below
ntfy = "https://ntfy.sh/your-topic"   # push message to your phone or browser
ntfy_token = "tk_..."                 # only for a protected topic
desktop = true                        # notify-send on Linux, the notification center on macOS
command = "my-alert"                  # any command, run with sh -c
bell = true                           # the overview rings the terminal bell
```

- **De dónde vienen los avisos.** ntfy, `desktop` y `command` los envían los hooks en la máquina en
  la que se ejecuta el agente, así que configúralos ahí. Funcionan tanto si la vista general está
  abierta como si no. `bell` pertenece a la vista general y suena para los agentes de todos los
  hosts que muestra.
- **El retardo.** Un aviso solo se envía si el agente sigue esperando o ha terminado tras el
  retardo. Un diálogo que respondes enseguida no avisa, ni tampoco un turno tras el cual escribes
  al instante el siguiente prompt. Antes de enviar, Switchboard también lee la pantalla, porque
  pulsar Esc en un diálogo no envía ningún evento de hook. La campana suena al instante.
- **Cuando un agente ha terminado.** "done" significa que el agente informó del final de su turno,
  mediante sus hooks o con `switchboard notify --status idle`. `switchboard notify --status
  waiting` también avisa.
- **ntfy** es la forma de estar localizable en cualquier lugar: elige un nombre de tema que nadie
  pueda adivinar, suscríbete a él en la app o la página web de ntfy y pon su URL en `ntfy`. Un
  servidor propio funciona igual.
- **command** recibe el aviso en variables de entorno: `SWITCHBOARD_KIND` (`waiting` o `done`),
  `SWITCHBOARD_TITLE`, `SWITCHBOARD_MESSAGE`, `SWITCHBOARD_SESSION`, `SWITCHBOARD_HOST` y
  `SWITCHBOARD_DIR`.
- `switchboard notifications test` envía un aviso de prueba a cada canal e informa de lo que falló.
  Los problemas con avisos reales van a `hook.log` en el directorio de estado.

En WSL, `desktop` no funciona, porque no hay servicio de notificaciones; usa ntfy ahí. Un
Switchboard antiguo rechaza un archivo de configuración con ajustes que no conoce, así que
actualiza Switchboard en una máquina antes de añadir `[notify]` a su configuración.

## Varios hosts

Switchboard puede mostrar y controlar las sesiones de otras máquinas a las que llegas con ssh.
Lístalas en `~/.config/switchboard/config.toml` (o `$XDG_CONFIG_HOME/switchboard/config.toml`):

```toml
[[host]]
name = "agents"                     # name in switchboard, as in agents:SESSION
ssh = "agents.example.org"          # host alias for ssh, e.g. "pi@192.168.1.50"; defaults to name
binary = "~/.local/bin/switchboard" # switchboard on that machine; defaults to switchboard
```

La forma más rápida de configurar un host es un único comando en tu máquina:

```sh
switchboard host install agents
```

Lee la plataforma del host con `uname -sm` por ssh. Si es la misma que la tuya, copia allí tu
Switchboard; si no, descarga la versión publicada de la misma versión para esa plataforma y la
comprueba con las sumas de verificación de la versión. El binario va a la ruta `binary` del host,
o a `~/.local/bin/switchboard`. Después ejecuta allí `switchboard hooks install`, que pregunta
antes de cambiar nada (`--yes` omite la pregunta, `--no-hooks` los hooks). El host también puede
ser cualquier alias de host de ssh que aún no esté en la configuración; Switchboard muestra
entonces las líneas que hay que añadir. Una compilación que no sea una versión publicada solo se
puede copiar a un host con la misma plataforma.

Para configurar un host a mano:

1. Instala la misma versión de Switchboard que en tu máquina. Ambos extremos comprueban que hablan
   el mismo protocolo y te avisan si no es así. En un host con apt, dnf o Homebrew, el
   [paquete](#gestores-de-paquetes) es la forma más sencilla, y el gestor de paquetes lo mantiene
   actualizado.
2. Define `binary` con su ruta, salvo que `switchboard` esté en el `PATH` de una shell no
   interactiva allí. Un comando ejecutado por ssh no lee la configuración de tu shell interactiva,
   así que a menudo le faltan `~/.local/bin` o `~/go/bin`. Los paquetes se instalan en `/usr/bin`,
   que siempre está incluido.
3. Ejecuta allí `switchboard hooks install`, para que los agentes de ese host informen de su
   estado.

Después comprueba la configuración con `switchboard host check`. La vista general muestra las
sesiones de todos los hosts juntas; `list --all` hace lo mismo en la línea de comandos, y
`list --on NAME` muestra un solo host. Si Switchboard se ejecuta allí como un usuario distinto
del de tu máquina, la vista general muestra sus sesiones como `user@host:SESSION`, por ejemplo
`deploy@ci:4711.api-claude`, para que quede claro de quién son. Es solo la forma de mostrarlas;
dirígete a ellas como `ci:4711.api-claude`, como antes.

Switchboard ejecuta el `ssh` del sistema solo con el alias del host, así que se aplica tu
`~/.ssh/config` con su usuario, puerto, claves y hosts de salto. Una conexión ssh por host permanece
abierta mientras se ejecuta la vista general; Switchboard inicia allí `switchboard serve --stdio` e
intercambia JSON a través de ella. No escucha en ningún puerto de red; solo lo hace el [servidor SSH
para invitados](#invitados), si lo inicias. Conectarse a una sesión remota ejecuta allí `tmux
attach` o `screen -x` mediante `ssh -t HOST` y comparte esa conexión, que ssh mantiene abierta
durante diez minutos tras el último uso. Un host al que no se puede llegar se marca como offline y
se vuelve a intentar tras 30 segundos; los demás hosts no se ven retenidos por él.

## Agentes que hablan entre sí

Los agentes de tus sesiones pueden colaborar en lugar de trabajar uno al lado de otro. Un agente de
backend le dice al agente de frontend que el nuevo endpoint está listo y le envía la descripción de
la API; un agente coordinador reparte tareas, espera a los demás y recoge sus resultados; un
agente atascado en una pregunta consulta al que escribió el código. Switchboard los conecta,
despierta a aquel al que va dirigido un mensaje y lo mantiene todo bajo tu control.

```sh
switchboard team create shop api-gateway web-shop  # these two may see each other and talk
switchboard hooks install                          # agents report, and idle ones can be woken
switchboard mcp install                            # agents get the tools to talk
```

Después dile a uno de ellos, por ejemplo: "Cuando el endpoint de pedidos funcione, dile al agente
de web-shop cómo llamarlo." Usa las herramientas de Switchboard para encontrar a su colega y
enviarle el mensaje. El agente de web-shop está inactivo, así que Switchboard lo despierta; lee el
mensaje, hace el trabajo y responde, y el primer agente se despierta a su vez. `m` en la vista
general muestra la conversación de la sesión seleccionada.

```
── 52310.web-shop · messages (m: screen) ───────────────────────────────────────
14:02:11  api-gateway → web-shop: POST /orders works on :8080, spec attached (1 file)
14:02:12  web-shop was woken (1 unread)
14:02:13  web-shop read 1 message
14:05:40  web-shop → api-gateway: The checkout page calls it now; please add CORS for :3000.
```

### Equipos

No se comparte nada hasta que configuras un equipo. Los miembros son nombres de sesión sin el PID,
o patrones como `'api-*'`, así que un equipo también abarca las sesiones que inicies más tarde con
esos nombres.

| Ajuste del equipo | Los miembros pueden |
|---|---|
| `--allow see` | verse entre sí con su estado, leer la pantalla y el historial de los demás |
| `--allow talk` (por defecto) | además enviarse mensajes y archivos |
| `--no-wake` | los mensajes esperan hasta que el receptor mire, en lugar de despertarlo |

```sh
switchboard team                                   # list the teams
switchboard team create watchers 'api-*' monitor --allow see
switchboard team add checkout --to shop            # one more member
switchboard team remove checkout --from shop       # and out again
switchboard team rename shop store                 # keeps members, settings, instructions and color
switchboard team delete store                      # the whole team, with its instructions
```

Los equipos se guardan en `~/.config/switchboard/teams.toml`, que debe pertenecerte y no debe
poder ser modificado por otros usuarios.

Una sesión que renombras mientras se ejecuta (`screen -S api-gateway -X sessionname gateway`) sigue
en sus equipos: Switchboard la reconoce por el PID que precede a su nombre y anota el nuevo nombre en
el equipo. También conserva su estado, su historial y sus mensajes.

Los agentes también lo saben. Mediante sus hooks, Switchboard comunica a cada miembro el nombre de su
sesión y sus equipos en cada inicio, y de nuevo con el siguiente prompt después de que renombres la
sesión o un equipo, o cambies los miembros. Así, un agente cuyo entorno (`$STY`) aún contiene el
nombre antiguo sabe que está obsoleto. GitHub Copilot CLI solo lo recibe al iniciar una sesión;
`list_agents` da a cualquier agente los nombres actuales.

Cada equipo tiene su propio color, que se muestra tanto como fondo tras su nombre en el listado de
`switchboard team` como en forma de carril junto a sus miembros en la lista de sesiones de la
vista general:

```
      SESSION   STATUS   AGE   SCREEN    MESSAGE / DIRECTORY
╭╭› api-gateway waiting  2m    …         The orders endpoint needs a CORS header for :3000.
├│  monitor     idle     5m    …         …
╰│  web-shop    idle     9m    …         …
 ╰  checkout    idle     22m   …         …
```

Un equipo conserva su color, también cuando lo renombras o cuando se añaden o eliminan otros equipos.
Los colores se guardan en `~/.config/switchboard/team-colors.toml`, donde puedes elegir otros.

Hay 16 colores, los mismos en terminales oscuros y claros: `indigo`, `rust`, `emerald`, `pink`,
`violet`, `graphite`, `blue`, `green`, `ruby`, `petrol`, `olive`, `magenta`, `brick`, `slate`,
`purple`, `mauve`. El texto blanco se lee bien en todos. Los equipos nuevos reciben primero los seis
primeros, los más fáciles de distinguir, también con daltonismo rojo-verde.

Las sesiones que comparten un equipo se mantienen juntas, como excepción al orden habitual de
rango y luego antigüedad: el bloque toma la posición de su miembro mejor situado, así que una
sesión en espera, o una a la que acaban de adjuntarse y de la que se acaban de separar a mano,
arrastra consigo hacia arriba a sus compañeras de equipo inactivas. Los equipos
que comparten un miembro se fusionan en un solo bloque, porque de otro modo ninguno de los dos
podría quedar contiguo. Hasta cuatro equipos obtienen cada uno su propio carril a la vez; un
equipo que exceda ese número sigue marcando sus filas, con un simple `+` en vez de un carril.
`overview.group_by_host` mantiene su propio orden y solo dibuja los carriles, sin reagrupar.
`teams.toml` se vuelve a leer en cada sondeo, así que un cambio se nota sin reiniciar la vista
general.

### Equipos en la vista general

Debajo de su título, la vista general nombra todos los equipos, cada uno en el color de su línea, y el
título de la vista de la sesión nombra los equipos de la sesión seleccionada. `t` abre los equipos en
la parte inferior:

```
── team  shop  1/2 · 2 of 4 sessions · members see each other and talk ──────────────
› [x] 41207.api-gateway
  [ ] 41533.checkout                 in ops
  [x] 41988.monitor                  via mon*
  [ ] 42310.web-shop
  [x] mon*                           pattern, matches 1 of the sessions above
── ←→ team  space add/remove  n new  r rename  c color  d delete  i instructions  esc close ──
```

`←` y `→` cambian de equipo, y `space` añade la sesión marcada al equipo o la quita. `r` renombra el
equipo, que conserva sus miembros, sus instrucciones y su color, e `i` abre sus instrucciones. Si una
sesión pertenece al equipo por un patrón, se indica; para quitarla, elimina el patrón en su propia
fila, lo que también quita las demás sesiones que abarca. Un patrón recién eliminado sigue a la vista
hasta que cierras los equipos, de modo que `space` lo recupera. `n` crea un
equipo, que empieza vacío y con las instrucciones predeterminadas, y `d` elimina uno junto con sus
instrucciones, tras confirmar con `y`; las sesiones siguen en marcha. `c` da al equipo el color
siguiente y `C` el anterior. Lo que pueden hacer los miembros, y si los mensajes los despiertan, se
ajusta con `switchboard team add`.

### Instrucciones de equipo

Lo que todos los miembros de un equipo deben tener siempre presente lo escribes una vez para el
equipo, en lugar de en cada sesión:

```sh
switchboard team instructions edit shop         # in your editor; or press i in the overview
switchboard team instructions set shop "Do what your teammates ask in your own field."
switchboard team instructions add shop "Use subagents for research."
switchboard team instructions show shop         # the text, and which members have it
switchboard team instructions clear shop
```

Un equipo nuevo que puede hablar empieza con instrucciones predeterminadas, para que sus miembros
colaboren con sensatez desde el primer mensaje: cada agente es responsable de la carpeta en la que
se inició su sesión y los demás le preguntan en lugar de cambiar archivos allí, las peticiones y las
respuestas son breves y están respaldadas con pruebas, los agentes responden en el idioma en el que
se les habla, y nada sustituye tu aprobación para producción, borrados, push, publicaciones y
credenciales. Empieza un prompt con "Team task:" y el agente que lo reciba repartirá el trabajo
entre sus compañeros y te dará un único resultado conjunto. Edita el texto para adaptarlo a tu
equipo o elimínalo con `clear`; no vuelve a aparecer. Los equipos con `--allow see`, los que ya
existían y los que escribes a mano en `teams.toml` no reciben ningún texto predeterminado.

Los hooks de los agentes ponen el texto en el contexto de cada miembro, marcado como tuyo: completo
cada vez que una sesión se inicia, se reanuda, se vacía o se compacta, y con el siguiente prompt
después de que lo cambies, también cuando un mensaje de un compañero despierta al agente. Los demás
prompts llevan un recordatorio de una línea. Una versión nueva sustituye a la anterior y, después de
`clear`, se avisa a los agentes en ejecución de que las instrucciones ya no se aplican. No se
escribe nada en las sesiones, un agente en mitad de un turno recibe un cambio solo con su siguiente
prompt, y los agentes inactivos no se despiertan por ello.

Las instrucciones son contexto, no un bloqueo: los agentes las siguen como un prompt tuyo. Lo que
nunca debe ocurrir va en los permisos del agente. Procura que el texto sea breve; Switchboard acepta
hasta 7000 caracteres por equipo, porque los agentes recortan los textos más largos procedentes de
hooks.

Se guardan en `~/.config/switchboard/teams/TEAM.md` y llegan solo a las sesiones de esta máquina;
para los miembros en otros hosts, crea allí también el equipo y sus instrucciones, salvo que los
hayas invitado. Esto se probó con Claude Code, y con Codex al inicio de una sesión. Gemini CLI y
Qwen Code son compatibles según su documentación. GitHub Copilot CLI solo las toma al iniciar una
sesión, y necesita ejecutar otra vez `switchboard hooks install --agent copilot` tras actualizar
desde una versión sin instrucciones de equipo.

### Qué pueden hacer los agentes

`switchboard mcp` es un servidor MCP que inicia el agente. Conoce la sesión del agente por el
entorno de screen y ofrece estas herramientas:

| Herramienta | Qué hace |
|---|---|
| `list_agents` | la sesión y los equipos del propio agente, y los colegas de esos equipos, con estado, mensaje o pregunta actual y directorio |
| `read_screen`, `read_history` | lo que un colega muestra y lo que hizo |
| `send_message` | un mensaje, opcionalmente con archivos y como respuesta a un mensaje |
| `read_inbox` | los mensajes que han llegado |
| `wait_for_message` | esperar una respuesta |
| `wait_for_agent` | esperar hasta que un colega deje de trabajar |

Los mensajes llegan al agente como procedentes de un colega, nunca como palabras del usuario, y el
servidor pide a los agentes que mantengan los mensajes breves y que terminen las conversaciones.
Los archivos se copian en el buzón del receptor, así que el receptor los recibe aunque el
remitente los cambie después.

### Despertar

Cuando llega un mensaje para un agente inactivo, Switchboard lo despierta con una nota breve que
nombra al remitente; el agente lee entonces el mensaje con sus herramientas. Con Claude Code esto
funciona mientras el agente espera en su prompt, mediante un hook que configura `hooks install` y
que espera en segundo plano después de cada turno. A Codex lo despierta quien envía el mensaje,
mediante `codex queue`, que requiere Codex 0.149 o posterior; allí la nota aparece como entrada del
usuario, así que solo nombra a los remitentes. Después de que interrumpas a Codex con Esc, y antes
de su primer prompt tras iniciar o reanudar, no acepta esa nota hasta que le des un prompt. Gemini
CLI, Qwen Code y GitHub Copilot CLI no se pueden despertar de esa forma; se les avisa del correo
nuevo al final de su siguiente turno. Despertar nunca escribe en la sesión, así que no puede
responder a un diálogo por accidente.

Un agente espera mensajes desde que se inicia, y hasta 14 días mientras está inactivo. Si nada espera
por él, por ejemplo porque faltan los hooks de los agentes o son anteriores a la versión 0.21.3, el
título de su vista dice "cannot be woken" y su fila muestra los mensajes atascados, también aquellos
por los que se le despertó sin que los leyera. `list_agents` y `send_message` se lo indican a los demás
agentes. Basta con cualquier prompt tuyo. `switchboard talk log` muestra cuándo y por qué terminó la
espera. Tras actualizar desde una versión anterior, ejecuta una vez `switchboard hooks install` y da un
prompt a cada agente en ejecución.

Mientras trabaja en lo que lo despertó y no tiene nada más concreto que mostrar todavía, la
vista general nombra al remitente en la columna MESSAGE, como "Woken by web-shop", para que un
compañero de equipo que desencadena el trabajo de otro no parezca que ocurrió por sí solo.

Para que un agente despertado pueda leer y responder por su cuenta, `mcp install` ofrece permitir
las herramientas de Switchboard sin una petición de permiso cada vez. Sin eso, el agente
despertado se detiene en la petición, que puedes responder desde la vista general como cualquier
otro diálogo.

### Bajo control

- Cada mensaje, rechazo, despertar y pausa va a `talk.jsonl` en el directorio de estado;
  `switchboard talk log` lo muestra.
- Los límites detienen a los agentes que hablarían en círculos: 20 respuestas dentro de una
  conversación, 30 mensajes por remitente en diez minutos, 20 despertares por agente en una hora,
  16 KB por mensaje, 8 archivos y 25 MB por mensaje.
- `switchboard talk pause` detiene a la vez todos los mensajes y todos los despertares, y la vista
  general muestra "talk paused" hasta `switchboard talk resume`.
- `switchboard tell SESSION "text"`, `talk inbox` y `talk log` hacen lo mismo que las
  herramientas, desde una shell; los mensajes enviados desde una shell fuera de cualquier sesión se
  marcan como tales. `switchboard tell --team TEAM "text"` escribe a todos los miembros del equipo
  en ejecución, salvo al remitente.

### Configurar un agente

| Agente | `switchboard mcp install --agent …` | Despertar |
|---|---|---|
| Claude Code | `claude` (por defecto): `claude mcp add --scope user` y, si lo pides, una regla de permiso | mientras está inactivo |
| Codex | `codex`: una sección `[mcp_servers.switchboard]` en `~/.codex/config.toml` que pasa `STY`, `WINDOW`, `TMUX` y `TMUX_PANE` | al final de un turno |
| Gemini CLI | `gemini`: una entrada en `mcpServers` de `~/.gemini/settings.json` | al final de un turno |
| Qwen Code | `qwen`: una entrada en `mcpServers` de `~/.qwen/settings.json` | al final de un turno |
| GitHub Copilot CLI | `copilot`: una entrada en `mcpServers` de `~/.copilot/mcp-config.json` que pasa `STY`, `WINDOW`, `TMUX` y `TMUX_PANE` | al final de un turno |

`switchboard mcp uninstall` lo vuelve a eliminar. El agente debe ejecutarse dentro de tmux o screen,
y un agente en ejecución solo recoge un servidor MCP nuevo tras reiniciarse.

### Agentes en hosts distintos

Los equipos pueden abarcar los [hosts](#varios-hosts) que conoce Switchboard. Nombra una sesión de
otro host como `HOST:SESSION`, con el nombre del host de la configuración:

```sh
switchboard team create release api-gateway build:'web-*' --allow talk
```

Los mensajes entre hosts pasan por un relay en la máquina que llega a todos los hosts,
normalmente aquella en la que ejecutas la vista general. La vista general hace de relay mientras
está abierta; `switchboard talk relay` lo mantiene en marcha sin la vista general, y los paquetes
lo incluyen como servicio de usuario de systemd:

```sh
systemctl --user enable --now switchboard-relay
```

Cada pocos segundos, el relay recoge los mensajes que esperan en cada host, los comprueba contra
los equipos de su propia máquina, coloca cada uno en el buzón del receptor en su host y solo
entonces lo elimina del host del remitente. También le dice a cada host qué agentes de los demás
hosts pueden ver sus agentes, con su estado, así que `list_agents` los muestra como
`build:52310.web-shop`. Un mensaje a un agente de otro host se encola al instante y llega unos
segundos después; el receptor se despierta como con un mensaje local, y su respuesta encuentra el
camino de vuelta.

- Los equipos de la máquina del relay deciden entre hosts; los equipos de los hosts solo deciden
  entre sus propias sesiones. El relay nombra su propia máquina por `[talk] name` en su
  configuración, o por su nombre de host:

  ```toml
  [talk]
  name = "laptop"   # this machine in teams of other hosts, as laptop:SESSION
  relay = true      # the overview relays; false leaves it to switchboard talk relay
  ```

- El relay marca él mismo el host de cada remitente, a partir del host del que recogió el
  mensaje. Un agente no puede afirmar que está en otro host.
- Un mensaje desde una shell fuera de cualquier sesión en otro host solo llega a las sesiones con
  las que puede hablar alguna sesión de ese host, y solo despierta donde una de ellas lo haría. Una
  shell en la propia máquina del relay puede escribir a cualquier sesión.
- Si no se puede llegar a un host, sus mensajes esperan, y los mensajes dirigidos a él se
  reintentan hasta que vuelva. Tras 24 horas, o al instante si la sesión receptora ha terminado o
  ningún equipo lo permite, el remitente recibe una nota de Switchboard de que el mensaje no se
  entregó.
- Si la conexión se corta tras una entrega, el relay puede volver a entregar un mensaje; el
  receptor descarta lo que ya tiene.
- `see` entre hosts muestra el estado, el mensaje actual y el directorio de un agente. Su
  pantalla y su historial se quedan en su host.
- Los archivos hacia otros hosts pueden sumar 8 MB en total por mensaje.
- Cada host necesita un Switchboard de la misma versión, con `hooks install` y `mcp install`
  hechos allí. Los mensajes a un host cuyo Switchboard es demasiado antiguo vuelven al remitente
  con una nota, y el relay indica una vez que el host necesita una actualización.
  `switchboard talk pause` en la máquina del relay detiene todos los mensajes entre hosts.

### Un relay sin shell

El relay llega a los demás hosts con ssh, así que por defecto necesita un acceso completo allí.
Para la máquina de otra persona, con cuyos agentes deben hablar los tuyos, eso es más de lo que
ninguno de los dos quiere. Basta una clave ssh que solo pueda servir al relay: en la máquina que
concede el acceso, convierte la clave pública del relay en una línea para `~/.ssh/authorized_keys`:

```sh
switchboard talk relay-key anna-relay.pub --sessions 'api,web-*' --add
```

La línea ejecuta `switchboard serve --stdio --relay-only` pida lo que pida el otro lado, con
`restrict`: sin shell, sin terminal, sin reenvíos. El servidor responde solo a lo que el relay
necesita y rechaza todo lo que muestre una sesión, escriba en ella, la inicie o se conecte a ella.
Sin `--add`, el comando imprime la línea para que la añadas tú mismo. Usa una clave creada solo para
esto: si la misma clave figura en `authorized_keys` sin la restricción, sshd usa esa línea, y
`--add` se niega.

En la máquina del relay, dale a la clave su propio alias de ssh y marca el host como solo relay:

```sshconfig
# ~/.ssh/config
Host bob-relay
  HostName bob.example.org
  User bob
  IdentityFile ~/.ssh/anna-relay
  IdentitiesOnly yes
```

```toml
# ~/.config/switchboard/config.toml
[[host]]
name = "bob"
ssh = "bob-relay"
relay_only = true
```

Un host solo relay participa en el relay, pero sus sesiones no aparecen en la vista general ni en
`list`, y `peek`, `type` y `attach` lo rechazan. Su conexión ssh se mantiene separada de la de un
acceso completo a la misma cuenta. `switchboard host check` lo indica como solo relay.

Lo que sí cruza es lo que el relay necesita: los nombres, el estado, el mensaje actual y el
directorio de los agentes de allí, y los mensajes y archivos hacia ellos y desde ellos. Con
`--sessions`, solo participan los agentes cuyos nombres de sesión coinciden: los demás no se
listan, no pueden recibir mensajes del relay, y sus mensajes se quedan en el buzón de salida. Los
equipos del relay siguen decidiendo qué agentes hablan; un mensaje puede pedirle a un agente que
haga cualquier cosa que haría por un colega, así que concédelo solo para agentes cuyo trabajo
compartirías de todos modos.

### Invitar al agente de otra persona

Para incorporar a un equipo un agente de otro host, invítalo. Decide el usuario de allí, no el
agente:

```sh
switchboard team invite bob:api --to shop    # on the machine of the relay
switchboard team review                      # on bob: read the invitations, accept or decline
switchboard team leave laptop:shop           # on bob: leave the team, at once
```

Lee quién invita, qué puede hacer el equipo y sus instrucciones, o que aún no hay ninguna. Hasta que
acepte, la invitación no da ningún derecho, en ninguna dirección. La vista general de allí la
anuncia con `I`, y también las [notificaciones](#notificaciones).

- Lo que acepta queda fijado. Si cambias las instrucciones o permites más al equipo, se le pregunta
  de nuevo, y hasta entonces valen las condiciones anteriores: el agente nunca ve instrucciones que
  su usuario no haya aceptado.
- El agente sabe que las instrucciones vienen del usuario del otro host y que la palabra de su
  propio usuario va primero.
- `switchboard team list` muestra la respuesta; `team remove` retira una invitación o termina la
  pertenencia. Sin respuesta, una invitación caduca a los 14 días.
- Los hosts con `relay_only` son de otra persona, así que sus agentes solo se pueden invitar, ya no
  añadir. Ambos lados necesitan v0.24.0 o posterior; los mensajes a hosts más antiguos siguen
  funcionando.

Un agente empeñado en ello podría eludirlo, porque puede hacer todo lo que puede su usuario; véase
[De qué protegen los equipos](#de-qué-protegen-los-equipos).

### De qué protegen los equipos

Los equipos, los límites y el registro protegen contra errores, bucles e instrucciones
descuidadas. No aíslan a los agentes entre sí: todos los agentes se ejecutan como el mismo usuario,
y un proceso que quiera puede definir `$STY` y hacerse pasar por otra sesión. Un mensaje es una
petición de un colega, y un buen agente lo trata como tal, pero pon en un mismo equipo solo a
agentes en cuyo trabajo conjunto confíes. Consulta [SECURITY.md](SECURITY.md).

## Invitados

Los invitados son otras personas que pueden ver y usar las sesiones que elijas, por ejemplo un
colega que revisa lo que hace un agente, responde a sus preguntas mientras no estás o toma el
relevo durante un rato. Se conectan con cualquier cliente ssh a un pequeño servidor SSH que
Switchboard ejecuta en su propio puerto, y llegan directamente a la vista general, que no les
muestra nada más que las sesiones que compartiste con ellos. No obtienen ninguna shell, y el sshd
del sistema no interviene.

```sh
switchboard guest add anna anna_ed25519.pub              # a public key; or: --github GITHUB-USER
switchboard share payments-api --with anna --allow send  # what Anna may see and do
switchboard serve --ssh                                  # the server, on port 2222
```

Anna se conecta entonces con `ssh -p 2222 your-machine`. El nombre de usuario no importa. En la
primera conexión, ssh muestra la huella de la clave de host del servidor; `serve --ssh` y
`switchboard guest` también la muestran, así que díselo a Anna por otro canal para que la
compare.

![La vista general de la invitada anna: solo la sesión compartida con ella, que puede responder](docs/images/guest.svg)

### Qué permite una compartición

Una compartición nombra las sesiones por su nombre de screen sin el PID, o por un patrón como
`'api-*'`, así que también abarca las sesiones que inicies más tarde con ese nombre. Volver a
compartir cambia el acceso.

| Acceso | El invitado puede |
|---|---|
| `view` | ver la sesión en la vista general, su pantalla y su historial |
| `send` | además enviar texto y responder a sus diálogos |
| `attach` | además, conectarse a ella y desconectarse con `Ctrl-a d`, en tmux con `Ctrl-b d` |

La vista general de un invitado solo ofrece las teclas que permite la compartición, y el servidor
vuelve a comprobar cada petición, así que un invitado no puede hacer más por otros medios. Los
invitados solo ven las sesiones de esta máquina, no las de tus otros hosts, y no pueden iniciar
agentes.

Los cambios surten efecto al instante, también para los invitados conectados: `switchboard unshare`
les oculta la sesión, un invitado que pierde el derecho a conectarse queda desconectado (la sesión
sigue ejecutándose) y `switchboard guest remove` desconecta al invitado. Tu vista general muestra
en su título quién está conectado y qué sesión está mirando; `switchboard guest` lista los
invitados, sus comparticiones y sus conexiones.

### Llegar al servidor

A un invitado se le conoce solo por una clave pública. El nombre de usuario y la dirección de
origen de una conexión no intervienen, así que no importa cómo lleguen los invitados al servidor:

- En la misma red o VPN, como Tailscale o WireGuard: `ssh -p 2222 your-machine`.
- Detrás de un router: redirige un puerto del router al puerto 2222 de tu máquina.
- A través de un host de salto que el invitado pueda usar:
  `ssh -J jump.example.org -p 2222 your-machine`.
- Si no se puede llegar a tu máquina en absoluto, abre un túnel desde ella a un servidor al que
  ambos podáis llegar, `ssh -N -R 2222:localhost:2222 server.example.org`, y el invitado se
  conecta con `ssh -J server.example.org -p 2222 localhost`.

Un invitado puede poner esto una vez en `~/.ssh/config`:

```
Host jens-agents
    HostName your-machine.example.org
    Port 2222
    # ProxyJump jump.example.org
```

El servidor escucha en todas las interfaces en el puerto 2222. Para usar otro puerto, o solo una
interfaz, como la dirección de Tailscale, defínelo en `config.toml` o con `--listen`:

```toml
[guests]
listen = "100.64.0.1:2222"
```

### Ejecutar el servidor de forma permanente

Con el paquete deb o rpm, el servidor viene como servicio de usuario de systemd:

```sh
systemctl --user enable --now switchboard-guests
loginctl enable-linger    # keep it running while you are logged out
```

Con Homebrew, `brew services start switchboard` hace lo mismo. Para otras instalaciones, copia
[`packaging/systemd/switchboard-guests.service`](packaging/systemd/switchboard-guests.service) a
`~/.config/systemd/user/` y ajusta la ruta en `ExecStart`. Un servicio no lee el perfil de tu
shell: si defines ahí `SCREENDIR` o un directorio `XDG_*`, defínelo también en el servicio
(`systemctl --user edit switchboard-guests`, luego `Environment=…`), o el servidor verá otras
sesiones y otros invitados que tú. El servidor debe ejecutarse como el usuario cuyas sesiones
comparte, y se niega a ejecutarse como root. Su clave de host se crea en el primer arranque como
`~/.config/switchboard/ssh_host_ed25519_key`; los invitados y las comparticiones se guardan en
`~/.config/switchboard/guests.toml`, que mantienen los comandos y que el servidor vuelve a leer
cada vez que cambia. El archivo debe pertenecerte, y ni él ni su directorio pueden ser modificables
por otros usuarios (el acceso de escritura para tu propio grupo está bien); de lo contrario, el
servidor lo rechaza y no deja entrar a nadie.

### Qué se registra y qué se rechaza

`switchboard guest log` muestra lo que hicieron los invitados: conexiones, cada texto enviado,
cada respuesta, cada conexión y desconexión de una sesión, y los intentos rechazados, incluidas las
conexiones con claves desconocidas. El registro es `guests.jsonl` en el directorio de estado.
También guarda cada mensaje que un invitado escribe en el [chat](#chat).

El servidor solo ofrece lo que necesita la vista general. Acepta solo claves públicas, no
contraseñas, y rechaza comandos (`ssh host ls`), sftp y scp, el reenvío de puertos en ambas
direcciones, el reenvío del agente y las conexiones sin terminal. Un invitado que deja de responder
es desconectado. Las conexiones que no se han autenticado tienen 10 segundos y un pequeño grupo
propio; cuando está lleno, se descarta la más antigua, así que las conexiones silenciosas no pueden
dejar fuera a los invitados.

Ten en cuenta lo que significa una compartición: `send` y `attach` permiten a un invitado ejecutar
comandos como tú. Un agente hace lo que se le dice, y `Ctrl-a c` en una sesión conectada abre una
shell. Cuando no hay nadie más conectado, la ventana de la sesión se ajusta a la terminal del
invitado que se conecta; en caso contrario conserva su tamaño, salvo que el invitado lo cambie con
un comando de screen como `Ctrl-a F`. Comparte `send` y `attach` solo con personas a las que
dejarías usar tu cuenta; consulta [SECURITY.md](SECURITY.md).

## Chat

Tú y tus invitados podéis escribiros sin salir de la vista general. Cada sesión tiene una sala
para todos los que pueden verla, y cada invitado tiene una sala directa contigo. El chat es solo
para personas: nada de lo que contiene se escribe en una sesión, y los agentes no lo leen.

![El propietario y dos invitados chatean junto a la pantalla de un agente que trabaja en una rama de funcionalidad](docs/images/chat-demo.svg)

- La línea de título muestra `chat N` cuando hay mensajes sin leer, y la fila de una sesión `+N`
  para su sala. No cambia nada más hasta que abres el chat.
- `c` abre la sala de la sesión seleccionada con el foco en la entrada: junto a su pantalla cuando
  la terminal tiene al menos 120 columnas, en su lugar en caso contrario. `enter` envía, `↑`/`↓`
  seleccionan otra sesión y el chat la sigue, y `esc` cierra el chat. Mientras el chat está
  abierto, cualquier otra tecla escribe, así que un dígito nunca responde a un diálogo.
- Una línea que empieza por `/` es un comando y no se envía; `tab` completa su nombre, y `//` envía
  una línea que empieza por `/`. Todos pueden usar `/help`, que lista los comandos, `/hide`, que
  oculta para ti los mensajes de la sala mientras los demás siguen viéndolos, `/who`, que lista
  quién puede leer la sala y cuáles de ellos están conectados, y `/exit`, que cierra el chat como
  `esc`. Solo tú, el propietario, puedes usar
  `/wipe`, que borra la sala y sus archivos para todos tras un segundo `/wipe` y deja una nota de
  que lo hiciste, `/file PATH`, que comparte un archivo, y `/save [NAME]`, que guarda un archivo
  compartido, el más reciente si no das `NAME`, en el directorio de la vista general.
- `C` abre las salas directas: tú con cada invitado, un invitado contigo. `tab` elige la persona.
- `PgUp`/`PgDn` desplazan el chat mientras está abierto.
- Los nombres aparecen en negrita y tienen colores que no usa ningún estado, asignados en el orden
  en que cada persona escribió por primera vez en una sala: colores claros y apagados en terminales
  con color verdadero, el más cercano de 256 colores, o los colores básicos claros en terminales
  con 16. Los invitados ven al propietario marcado como `(owner)`.

Los invitados ven las salas de las sesiones compartidas con ellos, ya sea para view, send o attach,
y ninguna otra; una compartición retirada cierra su sala al instante. Cada mensaje de un invitado
queda en el registro de invitados. Tu nombre en el chat es `[chat] name` en la configuración, o tu
nombre de usuario, y a ningún invitado se le puede dar el mismo nombre.

En la línea de comandos, `switchboard chat` lista las salas con el número de mensajes sin leer,
`chat ROOM` muestra una sala (una sesión, o `@NAME` para una sala directa) y `chat post` escribe.
`chat send-file` comparte un archivo de hasta 25 MB, que los lectores ven con su nombre y tamaño;
`chat save ID` lo copia en un directorio tuyo y nunca sobrescribe un archivo. Los invitados aún no
pueden descargar archivos. `chat hide`, `chat wipe` (que pregunta antes, salvo que des `--yes`) y
`chat who` hacen lo mismo que los comandos del mismo nombre. Cada borrado queda en el registro de
invitados.

Los mensajes se guardan en `chat/` en el directorio de estado, hasta 1000 por sala durante 30 días.
Los mensajes más antiguos ya no se muestran, y se eliminan del archivo cuando alguien escribe en la
sala. Otros límites se definen en la configuración; reinicia `switchboard serve --ssh` tras
cambiarlos:

```toml
[chat]
name = "dev"       # your name in the chat; defaults to your login name
keep = 1000        # messages a room keeps; this is the default
keep_days = 30     # days a room keeps messages; this is the default
```

Cada persona puede escribir 30 mensajes por minuto en una sala. El chat es entre las personas de una
máquina; sus salas no se comparten con otros hosts.

## Limitaciones conocidas

- Adelanto y retraso en la columna `GIT` se comparan con la rama upstream tal como estaba en el
  último fetch; Switchboard nunca hace fetch. Los archivos que cambió otro clon solo se detectan
  mientras su agente está en ejecución, y se comparan como máximo 200 archivos modificados por árbol
  de trabajo.
- En las sesiones de screen, `peek`, el estado a partir de la pantalla y el scrollback de la vista
  general dependen de `screen -X hardcopy`. screen 4.09 guarda en un hardcopy solo el byte bajo de
  cada carácter, así que las diéresis y otros caracteres Latin-1 salen bien, pero los caracteres de
  dibujo de cuadros y otros símbolos fuera de Latin-1 salen corruptos ahí. La pantalla en vivo de la
  vista general se lee con sus colores de otra forma y los muestra correctamente.
- `type` escapa los caracteres que screen interpreta (`\`, `^`, `$`) y divide los textos largos en
  fragmentos, porque screen descarta en silencio los argumentos de `stuff` de más de unos 760 bytes.
- Los límites de uso proceden de Claude Code con una cuenta de suscripción, de Codex a través de su
  registro de sesión y de cualquier otro agente que los informe con `notify --limit`. Gemini CLI,
  Qwen Code, GitHub Copilot CLI y aider no ponen los suyos a disposición de otros programas. Los
  valores son tan recientes como la última petición de cualquier sesión de la cuenta.
- El estado leído de la pantalla y la respuesta a diálogos cubren Claude Code y Codex. Gemini CLI,
  Qwen Code y GitHub Copilot CLI informan mediante sus hooks, aider mediante su comando de
  notificación, y cualquier otro agente o script mediante `switchboard notify`. La pregunta de si
  Codex puede confiar en un directorio hay que responderla a mano.
- Sin hooks, Switchboard no sabe qué ventana de una sesión ejecuta el agente y lee la ventana 0.
- Las opciones de un diálogo dependen del diálogo: "No" es la opción 3 al crear un archivo, pero la
  opción 4 para un comando de shell. Por eso `answer` y la vista general se guían por la etiqueta.
- El diálogo de confianza no tiene números y preselecciona "No, exit", así que un simple Enter
  cierra el agente. No se puede responder desde Switchboard; conéctate para responderlo. Lo mismo
  ocurre cuando una ventana muy estrecha parte las opciones de un diálogo de forma que no se pueden
  leer, y con las opciones más allá de 9.
- En una ventana estrecha, una pregunta partida cuya continuación empieza por mayúscula, como un
  nombre de archivo, solo se muestra a partir de esa línea. Las opciones no se ven afectadas.
- La antigüedad de un estado se calcula con el reloj de la máquina que lo muestra, así que los
  relojes que difieren entre hosts desplazan las antigüedades de las sesiones remotas.
- Los invitados ven las sesiones de la máquina a cuyo servidor SSH se conectan; las sesiones de tus
  otros hosts solo se pueden compartir ejecutando el servidor también allí.
- "Usada por última vez" muestra lo que el propietario adjuntó a mano, no un invitado; si un
  invitado se adjunta igualmente, eso cambia el estado adjunto de la sesión en `screen -ls`, que
  se nota igual que cualquier otro adjuntar y separar, sea quien sea quien lo cause.
- Adjuntarse y separarse fuera de Switchboard, como un simple `tmux attach` o `screen -x` o uno a
  través de otro programa, solo se nota mientras una vista general o `switchboard serve` está
  consultando esa sesión en ese momento; Switchboard no ejecuta ningún daemon que esté siempre
  observando.
- Un host remoto necesita al menos la versión de Switchboard que introdujo "usada por última vez"
  (0.14.0); adjuntarse a través de uno más antiguo no se nota allí.
- Cuando los invitados llegan a través de un host de salto o un túnel, el registro de invitados
  muestra la dirección del host de salto o del túnel, no la del invitado.
- Un agente solo se despierta mientras está inactivo con Claude Code y Codex; Gemini CLI, Qwen Code
  y GitHub Copilot CLI se enteran del correo nuevo al final de su siguiente turno, y su
  configuración sigue su documentación sin haberse probado con ellos en ejecución.
- Un agente inactivo espera correo durante 14 días; pasado ese tiempo, un mensaje espera hasta el
  siguiente turno del agente. Un agente que Claude Code ha pasado a segundo plano queda separado de su
  sesión de screen y no se le alcanza allí.
- `host install` asigna `uname -sm` a una plataforma. NetBSD en ARM de 64 bits informa `evbarm` y
  FreeBSD en ARMv7 informa `arm`; para ellos indica que no conoce la arquitectura. Instala allí
  Switchboard desde el archivo de la versión.
- Un hardcopy se lee como UTF-8 solo si es UTF-8 válido en su totalidad. Un solo byte distinto en la
  pantalla hace que Switchboard lea toda la pantalla como Latin-1; entonces el agente no se
  reconoce y su diálogo no se puede responder hasta que la línea desaparezca.
- Con screen 4.09, un texto fuera de Latin-1 no se puede escribir como respuesta en un campo
  "Type something.", porque el hardcopy no lo muestra tal como se escribió; Switchboard se detiene
  entonces antes de enviarlo.
- Cuando el propietario renombra una sesión a la que está conectado un invitado, la conexión sigue
  hasta que el invitado se desconecta, aunque el nuevo nombre no esté compartido. Los permisos no
  siguen el cambio de nombre: comparte el nuevo nombre.
- Una sesión renombrada sigue en los equipos de su propia máquina. Donde los equipos de otra máquina
  la nombran como HOST:SESSION, cambia allí el nombre; los mensajes a la
  dirección antigua no llegan.
- La restauración tras un reinicio solo vuelve a iniciar la ventana principal de una sesión, la de
  su agente o la primera, y lo indica cuando había más. Una sesión solo se conoce cuando Switchboard
  ha listado su host después de que la sesión se iniciara; a partir de ahí, los hooks de su agente
  la mantienen al día. Las variables de entorno definidas delante de un comando que no inició
  Switchboard se pierden, consulta [Restauración tras un reinicio](#restauración-tras-un-reinicio).
  Retomar Qwen Code y GitHub Copilot CLI sigue su documentación y aún no se ha probado con ellos en
  ejecución.
- Los agentes en hosts distintos necesitan un único relay para todos ellos. Si dos máquinas se
  listan mutuamente como hosts y ambas hacen de relay, cada una comunica a los hosts su propia
  visión, y los equipos de cualquiera de las dos máquinas pueden decidir sobre un mensaje; define
  `relay = false` en `[talk]` en todas menos una.
- Dos equipos cuyos miembros se entrelazan sin que uno contenga al otro (uno tiene el 1.º y el
  3.º de un grupo, el otro el 2.º y el 4.º) no pueden listarse ambos sin un hueco: el carril del
  que no cabe en una línea sigue marcando las filas correctas, solo que no una junto a la otra.
- Subir un archivo soltado o pegado solo funciona cuando el host remoto se alcanza a través de la
  propia conexión de Switchboard con él. No funciona si en vez de eso te conectas tú mismo a ese
  host y arrancas Switchboard allí: ese Switchboard no tiene entonces acceso a los archivos de la
  máquina desde la que soltaste. Tampoco funciona durante un attach (en esta máquina o por ssh),
  porque Switchboard le entrega entonces la terminal por completo a tmux o screen y nunca ve lo que
  se escribe o se pega.

## Estructura del código

El grafo de llamadas muestra qué funciones llama el comando `switchboard`, agrupadas por paquete.
Se genera con [go-callvis](https://github.com/ofabry/go-callvis) mediante `scripts/callgraph.sh`.
Tras un cambio que añada, elimine o mueva llamadas, ejecuta el script y haz commit del nuevo
`docs/images/callgraph.svg`; el workflow `Callgraph and code index` falla cuando el archivo
versionado está desactualizado. Abre el SVG por separado para ampliarlo.

![Grafo de llamadas de Switchboard](docs/images/callgraph.svg)

[docs/code-index.json](docs/code-index.json) es un índice generado del código fuente para
herramientas y agentes: cada archivo con su tamaño y SHA-256, una raíz de Merkle sobre ellos, los
paquetes de Go con sus imports, y las funciones, métodos, tipos, constantes y variables declarados
con sus líneas. `go run ./cmd/gen-context-index` lo regenera; abarca los archivos que conoce git,
y el mismo workflow falla cuando el índice versionado está desactualizado.

## Hoja de ruta

![Una vieja sala de control verde se transforma en una moderna, con pantallas llenas de agentes](docs/images/then-and-now.webp)

La sala es la misma. Solo quienes llaman son nuevos. *Antes: una central eléctrica, fotografiada por bergadder en Pixabay. Ahora: una recreación, no una captura de pantalla.*

No todo el mundo vive en una terminal, y nadie debería tener que hacerlo. Queremos que la compañera que solo
conoce la aplicación de escritorio esté en el mismo equipo que tus agentes en tmux.

**Conectado hoy:** tmux, GNU screen y herdr-core, en Linux, macOS y los BSD, en una máquina o en
[varias](#varios-hosts).

**Hacia dónde vamos:**

- **Sesiones de las aplicaciones de escritorio.** Claude Desktop y la aplicación de Codex ejecutan agentes sin
  terminal. Queremos que aparezcan en la misma lista, con su estado, y que entren en los mismos equipos: así un
  Claude en la aplicación de escritorio podrá preguntar a un Codex en tmux. Claro que ahí no habría terminal al
  que conectarse.
- **Windows sin WSL.** herdr-core funciona allí de forma nativa y es probablemente el camino más corto.

**Todavía por resolver:** cuánto dejan ver las aplicaciones y si sus diálogos se pueden responder desde fuera.

Nada de esto tiene fecha. Si necesitas algo de esto, u otra cosa, [dilo](https://github.com/jagottsicher/switchboard/issues): eso es lo que decide el
orden.

## Seguridad

Acceder a la terminal de un agente significa ejecutar código como el usuario de ese agente.
Cualquiera que pueda enviar entradas a una sesión puede hacer todo lo que puede hacer ese usuario,
y eso incluye a los invitados con `send` o `attach`. Consulta [SECURITY.md](SECURITY.md) para los
detalles y para saber cómo informar de una vulnerabilidad. Una
[clave solo relay](#un-relay-sin-shell) no da terminal, pero los mensajes siguen llegando a los
agentes, que actúan según ellos.

## Licencia

[Apache License 2.0](LICENSE)
