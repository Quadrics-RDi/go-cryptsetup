## go-cryptsetup

## pasos previos:
comprobar instalción de cryptosetup:
sudo cryptsetup --version




## compilar:
go build -o go-cryptsetup .


## archivo de prueba:
sudo dd if=/dev/zero of=luks.img bs=1M count=2048 status=progress

sudo chown $USER luks.img


## escribir cabecera(mejor usar format):
echo -n "password1234" | sudo cryptsetup luksFormat --type luks2 --batch-mode luks.img -


## Casos de uso

## dump:
./go-cryptsetup dump luks.img
./go-cryptsetup -v dump luks.img


respuesta de cryptsetup oficail de referncia:
sudo cryptsetup luksDump luks.img


## inspect(vuelca la metadata interna de la cabecera LUKS2 en JSON):

solo lectura: -n no le afecta

opera sobre <devspec> (la imagen o el /dev/loopX), no sobre el nombre del mapping

es como dump, pero en crudo/JSON en vez de legible (keyslots, segmentos, digests, tokens, config)


1. inspect de la cabecera en json:
./go-cryptsetup inspect luks.img
./go-cryptsetup -v inspect luks.img

pedir explícitamente el volcado JSON (equivalente al por defecto):
./go-cryptsetup inspect luks.img --dump-json-metadata

respuesta de cryptsetup oficial de referencia:
sudo cryptsetup luksDump --dump-json-metadata luks.img


2. inspect de la master key:
no modifica por tanto -n no le afecta
./go-cryptsetup inspect luks.img --dump-volume-key

respuesta de cryptsetup oficial de referencia:
sudo cryptsetup luksDump --dump-volume-key luks.img


## check:
./go-cryptsetup check luks.img
./go-cryptsetup check nada.img
./go-cryptsetup -q check luks.img
./go-cryptsetup check luks.img -v


## format:

convertir a disco, montar el loop:
sudo losetup -f --show luks.img



dry-run:
sudo ./go-cryptsetup -n format /dev/loop0

real format:
sudo ./go-cryptsetup format /dev/loop0
sin montar el loop:
sudo ./go-cryptsetup format luks.img


respuesta de cryptsetup oficail de referncia:
sudo cryptsetup isLuks /dev/loop0 && echo "SÍ ES LUKS"
ver metadatos:
sudo cryptsetup luksDump /dev/loop0


prueba con keyfile (-f)
echo -n "test1234" > /tmp/clave.txt
sudo ./go-cryptsetup -q format /dev/loop0 -f /tmp/clave.txt


soltar el loop (deshace la conversión a disco):
sudo losetup -d /dev/loop0


## open(crea un segundo dispositov /dev/mapper/mivol que es una ventana a los datos, no a la cabecera):

necesita el loop montado y ya formateado (ver format)
sudo losetup -f --show luks.img

dry-run:
sudo ./go-cryptsetup -n open /dev/loop0 mivol

real open:
sudo ./go-cryptsetup open /dev/loop0 mivol

con keyfile (-f):
echo -n "test1234" > /tmp/clave.txt
sudo ./go-cryptsetup open /dev/loop0 mivol -f /tmp/clave.txt


comprobar que el mapping existe:
ls -l /dev/mapper/mivol


respuesta de cryptsetup oficail de referncia:
sudo cryptsetup open /dev/loop0 mivol
sudo cryptsetup status mivol


## suspend(bloquea la IO del mapping y borra la clave de memoria):

necesita el mapping abierto (ver open)

el mapping NO desaparece: queda parado hasta reanudarlo


dry-run:
sudo ./go-cryptsetup -n suspend mivol

real suspend:
sudo ./go-cryptsetup suspend mivol


comprobar que está suspendido (SUSPENDED en el estado):
sudo dmsetup info mivol


reanudar (resume todavía no está implementado en la CLI):
sudo dmsetup resume mivol


respuesta de cryptsetup oficial de referencia:
sudo cryptsetup luksSuspend mivol
sudo cryptsetup luksResume mivol


## resume(reanuda lo que suspendió suspend):

necesita el mapping suspendido (ver suspend)

pide la passphrase: al suspender se borró la clave de memoria

lleva devspec ADEMÁS del nombre, porque la librería tiene que releer la cabecera


dry-run:
sudo ./go-cryptsetup -n resume /dev/loop0 mivol

real resume:
sudo ./go-cryptsetup resume /dev/loop0 mivol

con keyfile (-f):
echo -n "test1234" > /tmp/clave.txt
sudo ./go-cryptsetup resume /dev/loop0 mivol -f /tmp/clave.txt


comprobar que ya no está suspendido (ACTIVE en el estado):
sudo dmsetup info mivol


respuesta de cryptsetup oficial de referencia:
sudo cryptsetup luksResume mivolsudo cryptsetup luksResume mivol


## status(informa del estado del mapping abierto):

necesita el mapping abierto (ver open)

solo lectura: -n no le afecta


real status:
sudo ./go-cryptsetup status mivol
sudo ./go-cryptsetup -v status mivol


con el mapping cerrado da error (no hay nada que mirar):
sudo ./go-cryptsetup status nada


respuesta de cryptsetup oficial de referencia:
sudo cryptsetup status mivol


## close(cierra la ventana):

deshace el open (hay que cerrar antes de soltar el loop)


dry-run:
sudo ./go-cryptsetup -n close mivol

real close:
sudo ./go-cryptsetup close mivol


comprobar que ya no existe:
ls -l /dev/mapper/mivol


respuesta de cryptsetup oficail de referncia:
sudo cryptsetup close mivol


# backup(guarda la metadata de la cabecera LUKS2 en un archivo):

lee <devspec> (la imagen o el /dev/loopX) y escribe un archivo nuevo

no toca el dispositivo, pero escribe un archivo: -n (dry-run) SÍ le afecta

guarda cabeceras, JSON y keyslots (lo necesario para recuperar el volumen)

no pisa un backup ya existente: si <file> existe, da error

se recomienda darle formato con nuestro comando:
sudo ./go-cryptsetup format luks.img

dry-run:
sudo ./go-cryptsetup -n backup luks.img luks.img.bak

real backup:
sudo ./go-cryptsetup backup luks.img luks.img.bak
sudo ./go-cryptsetup -v backup luks.img luks.img.bak


comprobar que el archivo existe:
ls -l luks.img.bak


respuesta de cryptsetup oficial de referencia:
sudo cryptsetup luksHeaderBackup luks.img --header-backup-file luks.img.bak


## restore(vuelca sobre el dispositivo la metadata guardada por backup):

lee <file> (el backup) y lo escribe sobre <devspec> (la imagen o el /dev/loopX)

deshace un backup: machaca la cabecera del dispositivo con la del archivo

escribe en el dispositivo: -n (dry-run) SÍ le afecta

el <file> tiene que existir: si no, da error


necesita un backup previo (ver backup)


dry-run:
sudo ./go-cryptsetup -n restore luks.img luks.img.bak

real restore:
sudo ./go-cryptsetup restore luks.img luks.img.bak
sudo ./go-cryptsetup -v restore luks.img luks.img.bak


comprobar que la cabecera sigue siendo LUKS tras restaurar:
sudo ./go-cryptsetup check luks.img


respuesta de cryptsetup oficial de referencia:
sudo cryptsetup luksHeaderRestore luks.img --header-backup-file luks.img.bak


## erase(borra TODOS los keyslots del volumen: DESTRUCTIVO):

irreversible: sin keyslots ningún passphrase abre el volumen, los datos quedan inaccesibles

opera sobre <devspec> (la imagen o el /dev/loopX)

escribe en el dispositivo: -n (dry-run) SÍ le afecta

hacer un backup antes por si acaso 


dry-run (no pregunta, no borra nada):
sudo ./go-cryptsetup -n erase luks.img

real erase (pide confirmación: teclear YES, salvo con -q):
sudo ./go-cryptsetup erase luks.img

sin preguntar (-q):
sudo ./go-cryptsetup -q erase luks.img

comprobar con dump antes y después, tras el erase los keyslots salen vacíos:
./go-cryptsetup -v dump luks.img


comprobar que ya no abre (open debería fallar con DIGEST FAIL):
sudo ./go-cryptsetup open /dev/loop0 mivol


respuesta de cryptsetup oficial de referencia:
sudo cryptsetup erase luks.img


## token add(añade un token luks2-keyring a la cabecera y lo asocia a un keyslot):

opera sobre <devspec> (la imagen o el /dev/loopX)

necesita el volumen ya formateado (ver format)

escribe metadata en la cabecera: -n (dry-run) SÍ le afecta

--key-description (-k) es obligatorio; --key-slot es opcional (0 por defecto)


dry-run:
sudo ./go-cryptsetup -n token add luks.img -k miclave

real token add:
sudo ./go-cryptsetup token add luks.img -k miclave
sudo ./go-cryptsetup token add luks.img -k miclave --key-slot 1
sudo ./go-cryptsetup -v token add luks.img -k miclave


comprobar que el token aparece en la metadata (sección "Tokens"):
sudo ./go-cryptsetup inspect luks.img --dump-json-metadata


respuesta de cryptsetup oficial de referencia:
sudo cryptsetup token add --key-description miclave --key-slot 0 luks.img


## borrar:
rm luks.img
rm go-cryptsetup
