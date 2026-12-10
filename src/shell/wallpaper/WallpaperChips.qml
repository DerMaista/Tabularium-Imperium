pragma ComponentBehavior: Bound

import QtQuick

import qs.services
import qs.widgets

Item {
    id: root

    required property var screen

    readonly property real screenw: root.screen ? root.screen.width : root.width
    readonly property real screenh: root.screen ? root.screen.height : root.height
    readonly property real uniformMargin: Math.max(Math.min(root.screenw, root.screenh) * 0.01, 15)
    readonly property real strokeWidth: root.uniformMargin / 6

    // Snapped, the parent spans the full screen height and the chips move
    // up/down until their outer edges sit on the monitor's top and bottom edges.
    readonly property bool snapped: SnapService.snapped

    // How far each chip row reaches in: its tallest chip, taken directly, since
    // the rows' children rects don't reliably shrink after the chips move and
    // can't be trusted across a snap toggle.
    readonly property real topExtent: Math.max(clock.height, workspaces.height, layoutIndicator.height, keymodeIndicator.height, notifications.height, windowTitle.height, logout.height, sysmon.height, storage.height, battery.height, privacy.height, tray.height)
    readonly property real bottomExtent: Math.max(network.height, ipAddress.height, uptime.height, media.height, volume.height, brightness.height, caffeine.height, doNotDisturb.height, powerMode.height)

    // Snapped, the chips' top edge is the monitor edge, so their height is all
    // the room they take.
    readonly property real topheight: root.topExtent + (root.snapped ? 0 : root.uniformMargin / 2)

    Item {
        id: topContent

        anchors.fill: parent

        Clock {
            id: clock
            screen: root.screen
            anchors {
                horizontalCenter: parent.horizontalCenter
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? clock.height / 2 : root.strokeWidth / 2
            }
        }

        Workspaces {
            id: workspaces
            screen: root.screen
            anchors {
                left: parent.left
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? workspaces.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        LayoutIndicator {
            id: layoutIndicator

            screen: root.screen
            anchors {
                left: workspaces.right
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? layoutIndicator.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        KeymodeIndicator {
            id: keymodeIndicator

            screen: root.screen
            anchors {
                left: layoutIndicator.visible ? layoutIndicator.right : workspaces.right
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? keymodeIndicator.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Notifications {
            id: notifications

            screen: root.screen
            anchors {
                left: keymodeIndicator.visible ? keymodeIndicator.right
                    : layoutIndicator.visible ? layoutIndicator.right
                    : workspaces.right
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? notifications.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        WindowTitle {
            id: windowTitle

            screen: root.screen
            maximumWidth: clock.x - windowTitle.x - root.uniformMargin
            anchors {
                left: notifications.visible ? notifications.right
                    : keymodeIndicator.visible ? keymodeIndicator.right
                    : layoutIndicator.visible ? layoutIndicator.right
                    : workspaces.right
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? windowTitle.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Logout {
            id: logout

            screen: root.screen
            anchors {
                right: parent.right
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? logout.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        

        SysMonitor {
            id: sysmon

            screen: root.screen
            anchors {
                right: logout.left
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? sysmon.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Storage {
            id: storage

            screen: root.screen
            anchors {
                right: sysmon.left
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? storage.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Battery {
            id: battery

            screen: root.screen
            anchors {
                right: storage.left
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? battery.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Privacy {
            id: privacy

            screen: root.screen
            anchors {
                right: battery.visible ? battery.left : storage.left
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? privacy.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Tray {
            id: tray

            screen: root.screen
            anchors {
                right: privacy.visible ? privacy.left : battery.visible ? battery.left : storage.left
                verticalCenter: parent.top
                verticalCenterOffset: root.snapped ? tray.height / 2 : root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }
    }
    Item {
        id: bottomContent

        anchors.fill: parent

        Network {
            id: network

            screen: root.screen
            anchors {
                left: parent.left
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -network.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        IpAddress {
            id: ipAddress

            screen: root.screen
            anchors {
                left: network.right
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -ipAddress.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Uptime {
            id: uptime

            screen: root.screen
            anchors {
                left: ipAddress.right
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -uptime.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        MprisMedia {
            id: media

            screen: root.screen
            anchors {
                horizontalCenter: parent.horizontalCenter
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -media.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Volume {
            id: volume

            screen: root.screen
            anchors {
                right: parent.right
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -volume.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Brightness {
            id: brightness

            screen: root.screen
            anchors {
                right: volume.left
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -brightness.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        Caffeine {
            id: caffeine

            screen: root.screen
            anchors {
                right: brightness.left
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -caffeine.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        DoNotDisturb {
            id: doNotDisturb

            screen: root.screen
            anchors {
                right: caffeine.visible ? caffeine.left : brightness.left
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -doNotDisturb.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }

        PowerMode {
            id: powerMode

            screen: root.screen
            anchors {
                right: doNotDisturb.left
                verticalCenter: parent.bottom
                verticalCenterOffset: root.snapped ? -powerMode.height / 2 : -root.strokeWidth / 2
                margins: root.uniformMargin
            }
        }
    }
}
