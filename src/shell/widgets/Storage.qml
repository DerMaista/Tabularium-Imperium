import qs.services

Chip {
    id: root

    Ref {
        service: MetricsService
        module: "disk"
    }

    ChipText {
        icon: true
        accent: true
        text: "󰋊"
    }

    ChipText {
        text: MetricsService.diskPercent
    }
}
