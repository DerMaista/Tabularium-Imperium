pragma Singleton
pragma ComponentBehavior: Bound

import QtQuick
import Quickshell

import qs.config

// Snap mode: the chips move up/down until their outer edges sit on the
// monitor's top and bottom edges; the frame's top and bottom lines follow them. Starts from the bar.snap config key;
// the IPC toggle only changes the running shell.
Singleton {
    id: root

    property bool snapped: Config.barSnap

    function set(on) {
        root.snapped = on;
    }

    function toggle() {
        root.snapped = !root.snapped;
    }
}
