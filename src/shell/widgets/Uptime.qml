import qs.services

Chip {
    id: root

    Ref {
        service: MetricsService
        module: "uptime"
    }

    ChipText {
        icon: true
        accent: true
        text: "󰔛"
    }

    ChipText {
        text: MetricsService.uptimeText
    }
}
