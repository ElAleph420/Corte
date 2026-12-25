# Compilar y probar Corte

La versión de referencia se compiló con Go 1.26.5 para Windows x64. La aplicación utiliza la biblioteca estándar de Go y lleva la interfaz integrada. No necesita Node.js ni Python para compilarse o ejecutarse.

## Windows con PowerShell

Desde la carpeta que contiene `go.mod`, ejecuta estos comandos.

```powershell
go test -count=1 -v ./...
go vet ./...
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o Corte.exe .
.\Corte.exe
```

### Primera ejecución

El ejecutable solicita autorización para instalarse en `%LOCALAPPDATA%\Corte`. Crea accesos directos para el escritorio y el inicio de sesión. El programa queda en la bandeja del sistema al cerrar la ventana.

Si ya hay una copia instalada, abrir el ejecutable de otra carpeta inicia la copia instalada. Para probar una nueva compilación, exporta antes los datos desde Ajustes, elige **Pausar y salir** en la bandeja y sustituye únicamente el ejecutable del directorio de instalación.

### Comprobación manual de la integración nativa

1. Cierra la ventana de Corte y comprueba que sigue su icono en la bandeja.
2. Abre DaVinci Resolve. La ventana de Corte debería abrirse y mostrar «Resolve conectado».
3. Inicia un proyecto de prueba y completa la primera fase. Comprueba que se conserva su tiempo y que el contador pasa a la segunda.
4. Cierra DaVinci Resolve. Cuando termine su proceso, comprueba que el proyecto pasa a «En pausa» y que el reloj se detiene.
5. Abre Resolve de nuevo. El proyecto debe conservar los tiempos y esperar a que pulses **Reanudar**. Si la ventana de Corte seguía abierta o minimizada, debe quedarse como estaba.

Para desinstalar, desactiva el inicio con Windows en Ajustes, guarda, elige **Pausar y salir** y elimina el acceso del escritorio y el ejecutable instalado. Guarda los datos de los proyectos que quieras conservar.

## Compilación cruzada desde Linux

```sh
go test -count=1 -v ./...
go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o Corte.exe .
```

### Prueba de interfaz

El [adaptador de Linux](platform_linux.go) sirve para desarrollo y pruebas. La [prueba de integración](pruebas/integracion.py) crea datos temporales, inicia el servidor, usa Playwright y simula la entrada y salida de Resolve mediante un proceso de prueba. Ejecútala sin otro proceso llamado `Resolve.exe`.

```sh
python3 -m venv .venv
.venv/bin/python -m pip install playwright
.venv/bin/python -m playwright install chromium
go build -buildvcs=false -o /tmp/corte-prueba .
CORTE_BIN=/tmp/corte-prueba .venv/bin/python pruebas/integracion.py
```

Si tienes una copia de Chromium instalada, puedes indicar su ruta en la variable de entorno `CHROMIUM` y omitir la descarga del navegador. La prueba comprueba el cambio de fase y de proyecto, el cálculo de las tarifas, la restauración de copias y la pausa automática.

## Recursos de Windows

El archivo `icon_windows_amd64.syso` contiene los iconos y el manifiesto de Windows. Se incluye para que Go pueda compilar el proyecto directamente. Puedes regenerarlo desde los PNG del repositorio con `python3 build/resource.py`. Si cambias el logotipo SVG, genera antes los PNG con `node build/icon.cjs` y la dependencia de desarrollo `@resvg/resvg-js`.

Las [licencias de terceros](licenses/) cubren Go, Lucide, Inter, Space Grotesk y DM Mono.
