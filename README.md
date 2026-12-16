# Corte

**Gestor local de proyectos de edición de vídeo para Windows.** Organiza el trabajo por fases, registra el tiempo dedicado a cada una y compara dos formas de presupuestar una entrega.

![Montaje musical en producción, con el cronómetro activo en Efectos y una nota para retomar la edición](docs/img/proyecto.png)

## El problema

Un vídeo de 90 segundos puede llevar varias horas de montaje. Cuando hay varios proyectos abiertos, la duración del archivo final dice poco sobre el trabajo invertido. También es fácil olvidar qué plano quedaba por corregir o dejar el cronómetro en marcha al cerrar el editor.

Corte nació de un flujo de trabajo con DaVinci Resolve. Cada vídeo conserva su fase actual, sus tiempos y una nota para la siguiente sesión. Solo un proyecto puede estar en producción a la vez.

## Cómo se usa

1. **Elige una plantilla.** Montaje musical, montaje gaming o vídeo corto. Puedes añadir fases opcionales o saltarte las que no necesites.
2. **Inicia la sesión.** Al completar una fase, el cronómetro pasa a la siguiente. Si cambias de proyecto, el anterior queda en pausa.
3. **Retoma la edición.** Corte abre su ventana cuando detecta DaVinci Resolve y pausa el proyecto activo cuando termina el proceso. Tú eliges qué vídeo reanudar.
4. **Compara precios.** Al finalizar, introduce la duración del vídeo exportado. Corte calcula los importes por horas de trabajo y por minutos entregados.

| Plantillas de edición | Presupuesto al finalizar |
| --- | --- |
| [![Selección de los tres tipos de vídeo](docs/img/plantillas.png)](docs/img/plantillas.png) | [![Comparación de presupuestos del proyecto Última ronda](docs/img/presupuesto.png)](docs/img/presupuesto.png) |

Las capturas muestran la aplicación con proyectos ficticios y la detección de Resolve simulada.

## Un ejemplo de presupuesto

En **Última ronda**, un montaje de gaming de 1 minuto y 30 segundos, se dedicaron 2 horas y 15 minutos al corte, montaje y subtitulado.

| Fase | Tiempo trabajado | Tarifa por hora | Tarifa por minuto final |
| --- | ---: | ---: | ---: |
| Corte bruto | 30 min | 15 €/h | 2 €/min |
| Montaje | 90 min | 20 €/h | 5 €/min |
| Subtítulos | 15 min | 20 €/h | 3 €/min |
| **Importe del proyecto** | **2 h 15 min** | **42,50 €** | **15,00 €** |

Con estas tarifas de ejemplo, cobrar por minuto dejaría una diferencia de 27,50 €. Para cubrir los 42,50 € harían falta **28,34 €/min**, redondeando al alza. Cada fase tiene tarifas editables. Las fases omitidas quedan fuera del precio y cada proyecto finalizado conserva las tarifas de ese momento.

## Decisiones técnicas

| Componente | Implementación |
| --- | --- |
| [Modelo de proyecto](model.go) | Go. Valida el orden de las fases y calcula los importes en céntimos para evitar errores de coma flotante. |
| [Servidor y guardado](main.go) | API HTTP en la interfaz de bucle local. Cada cambio comprueba la revisión de los datos para evitar que una ventana sobrescriba cambios de otra. |
| [Integración con Windows](platform_windows.go) | API de Windows para la bandeja del sistema, el inicio de sesión y la detección de `Resolve.exe`. |
| [Interfaz](ui/) | HTML, CSS, JavaScript y SVG integrados en el ejecutable mediante `go:embed`. La interfaz se muestra en Edge o en el navegador predeterminado. |

Corte guarda los proyectos en JSON dentro de `%LOCALAPPDATA%\Corte`. Escribe primero en un archivo temporal y conserva la versión anterior como copia de seguridad. Durante la producción guarda el tiempo aproximadamente cada diez segundos. Los vídeos originales permanecen en sus carpetas.

## Ejecutar en Windows x64

El repositorio contiene el código fuente. Con Go 1.26.5 instalado, abre PowerShell en la raíz y ejecuta estos comandos.

```powershell
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o Corte.exe .
.\Corte.exe
```

El primer inicio pide permiso para instalar Corte en el perfil del usuario y crear los accesos directos. El inicio con Windows se puede desactivar en Ajustes.

[Guía de compilación y pruebas](COMPILAR.md) · [Pruebas del modelo y del servidor](model_test.go) · [Prueba de integración](pruebas/integracion.py)

## Alcance y validación

Corte detecta el proceso de Resolve. La selección de proyecto y el avance de las fases son manuales. Las pruebas en Linux cubren la interfaz, el cronómetro, los presupuestos y la recuperación de datos. Para comprobar la apertura y la pausa se usa un proceso de prueba llamado `Resolve.exe`. Queda pendiente validar la integración nativa con una instalación real de DaVinci Resolve en Windows.

## Créditos

El flujo de edición y los requisitos surgen de una necesidad personal. La implementación, las pruebas y la documentación se prepararon con asistencia de IA mediante Codex. Las fuentes tipográficas, los iconos y Go conservan sus [licencias de terceros](licenses/).
