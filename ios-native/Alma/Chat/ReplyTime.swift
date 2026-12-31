// The small time under a reply: the clock alone today, the day too before that.

import SwiftUI

struct ReplyTime: View {
    let date: Date

    static func label(_ date: Date, now: Date = Date()) -> String {
        let cal = Calendar.current
        let time = date.formatted(date: .omitted, time: .shortened)
        if cal.isDateInToday(date) { return time }
        if cal.isDateInYesterday(date) { return String(localized: "Yesterday \(time)") }
        if let d = cal.dateComponents([.day], from: date, to: now).day, d < 7 {
            return date.formatted(.dateTime.weekday(.wide)) + " " + time
        }
        return date.formatted(.dateTime.month(.abbreviated).day()) + " " + time
    }

    var body: some View {
        Text(Self.label(date))
            .font(.caption2.monospacedDigit())
            .foregroundStyle(Theme.Text.tertiary)
            .accessibilityLabel(date.formatted(date: .abbreviated, time: .shortened))
    }
}
