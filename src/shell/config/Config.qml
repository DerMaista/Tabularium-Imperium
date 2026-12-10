pragma Singleton

import Quickshell
import Quickshell.Io
import QtQuick

Singleton {
    id: root

    readonly property string configDir: (Quickshell.env("XDG_CONFIG_HOME") || Quickshell.env("HOME") + "/.config") + "/tabularium-imperium"

    property alias fontfamily: textConfig.fontfamily
    property alias fontsize: textConfig.fontsize
    property alias notificationsTimeout: notificationsConfig.timeout
    property alias notificationsHistoryLimit: notificationsConfig.historyLimit
    property alias notificationsPopupLimit: notificationsConfig.popupLimit
    property alias osdTimeout: osdConfig.timeout
    property alias trayMonochrome: trayConfig.monochrome
    property alias privacyIgnore: privacyConfig.ignore
    property alias lockIdleTimeout: lockConfig.idleTimeout
    property alias lockFlyout: lockConfig.flyout
    property alias lockMaxFailures: lockConfig.maxFailures
    property alias lockoutSeconds: lockConfig.lockoutSeconds
    property alias lockOnStartup: lockConfig.lockOnStartup
    property alias lockFingerprint: lockConfig.fingerprint
    property alias barHeight: barConfig.height
    property alias barSnap: barConfig.snap
    property alias wallpaperMode: wallpaperModeConfig.mode
    property alias wallpaperDir: wallpaperConfig.wallpaperDir
    property alias wallpaperCmd: wallpaperConfig.wallpaperCmd

    readonly property int colorAnimDuration: Math.max(0, animConfig.colorDuration)

    readonly property int colorAnimEasing: {
        if (root.hasCustomBezier)
            return Easing.Bezier;
        return root.easingType(animConfig.colorEasing);
    }

    readonly property bool hasCustomBezier: {
        const points = animConfig.colorBezier;
        return !!points && points.length >= 4;
    }

    readonly property var colorAnimBezier: {
        if (!root.hasCustomBezier)
            return [0.25, 0.1, 0.25, 1.0, 1.0, 1.0];
        const p = animConfig.colorBezier;
        return [p[0], p[1], p[2], p[3], 1.0, 1.0];
    }

    function easingType(name) {
        const value = Easing[name];
        if (typeof value === "number")
            return value;
        console.warn("Config: unknown easing curve \"" + name + "\", falling back to OutCubic");
        return Easing.OutCubic;
    }

    FileView {
        id: file

        path: root.configDir + "/config.json"
        blockLoading: true
        watchChanges: true
        printErrors: false

        onFileChanged: reload()
        onAdapterUpdated: writeAdapter()

        JsonAdapter {
            id: adapter

            property JsonObject text: JsonObject {
                id: textConfig

                property string fontfamily: "monospace"
                property int fontsize: 14
            }

            property JsonObject notifications: JsonObject {
                id: notificationsConfig

                property int timeout: 5000
                property int historyLimit: 100
                property int popupLimit: 5
            }

            property JsonObject osd: JsonObject {
                id: osdConfig

                property int timeout: 2000
            }

            property JsonObject tray: JsonObject {
                id: trayConfig

                property bool monochrome: true
            }

            property JsonObject privacy: JsonObject {
                id: privacyConfig

                // Application names never reported by the privacy indicator.
                property var ignore: []
            }

            property JsonObject bar: JsonObject {
                id: barConfig

                property int height: 35
                // Chips flush against the monitor's top and bottom edges.
                property bool snap: true
            }

            property JsonObject animation: JsonObject {
                id: animConfig

                property int colorDuration: 400
                property string colorEasing: "OutCubic"
                property var colorBezier: []
            }

            property JsonObject theme: JsonObject {
                id: themeConfig

                property string command: ""
                property string configFile: ""
                property string templateFile: ""
                property string templatesDir: ""
            }

            property JsonObject sigil: JsonObject {
                id: sigilConfig
                property string dir: ""
            }

            property JsonObject wallpaper: JsonObject {
                id: wallpaperModeConfig

                // "sigil" or "image"; default until `blueshell wallpaper mode` picks one.
                property string mode: "sigil"
                // One folder of images per theme, <dir>/<theme>/, relative to the config dir.
                property string dir: "wallpapers"
            }

            property JsonObject lock: JsonObject {
                id: lockConfig

                property int idleTimeout: 300

                property bool flyout: true

                property int maxFailures: 3
                property int lockoutSeconds: 10
                property bool lockOnStartup: false
                property bool fingerprint: true
            }

            property JsonObject wallpaper_switcher: JsonObject {
                id: wallpaperConfig

                property string wallpaperDir
                property string wallpaperCmd
            }
        }
    }
}
