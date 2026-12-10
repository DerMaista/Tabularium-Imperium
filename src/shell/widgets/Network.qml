import qs.services

Chip {
    id: root

    visible: NetworkService.available
    implicitWidth: NetworkService.available ? root.contentWidth : 0
    implicitHeight: NetworkService.available ? root.contentHeight : 0

    ChipText {
        icon: true
        accent: true
        text: {
            if (!NetworkService.connected)
                return "󰌙";
            return NetworkService.type === "wifi" ? "󰖩" : "󰈀";
        }
    }

    ChipText {
        text: NetworkService.label
    }

    ChipText {
        accent: true
        visible: NetworkService.connected && NetworkService.type === "wifi"
        text: NetworkService.strength + "%"
    }
}
