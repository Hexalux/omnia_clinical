# Instalación de Omnia Clinical Edge (Debian & Android)

## 1. Debian / Ubuntu (`.deb` con icono y servicio `systemd`)

Archivo generado en: `dist/installers/omnia-edge_1.0.0_amd64.deb`

```bash
sudo dpkg -i omnia-edge_1.0.0_amd64.deb
sudo nano /etc/omnia-edge/edge.env   # Configura OMNIA_EDGE_TOKEN y OMNIA_EDGE_DEVICE_ID
sudo systemctl start omnia-edge
sudo systemctl status omnia-edge
```

Incluye:
- Binario `/usr/local/bin/omnia-edge` (`linux/amd64`, Go puro sin PostgreSQL)
- Servicio `systemd` `/etc/systemd/system/omnia-edge.service`
- Icono `/usr/share/icons/hicolor/256x256/apps/omnia-edge.png`
- Lanzador de escritorio `/usr/share/applications/omnia-edge.desktop`

Para regenerar el paquete localmente:
```bash
python packaging/debian/build_deb.py
```

---

## 2. Android (`.apk` con icono oficial Omnia Clinical)

El proyecto Android listo para compilar está en `mobile/omnia-edge-android/` con iconos `mipmap-mdpi` a `mipmap-xxxhdpi` generados desde `public/images/omnia-clinical-icon.png`.

### Compilación automática en GitHub Actions (sin instalar Android SDK local)
1. Al hacer push a `main`, se ejecuta el workflow **`Build Omnia Edge Android APK`**.
2. Entra a **GitHub → Actions → Build Omnia Edge Android APK → Artifacts**.
3. Descarga **`omnia-edge-android-apk`** (`app-debug.apk`) e instálalo en tus tablets/teléfonos Android.

*(Alternativa sin APK: usa el binario nativo `dist/edge/omnia-edge-android-arm64` en Termux.)*
