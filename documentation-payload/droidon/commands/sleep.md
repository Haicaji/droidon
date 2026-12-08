+++
title = "sleep"
chapter = false
weight = 116
hidden = false
+++

## Summary
Update the agent's sleep interval, jitter and backoff.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### interval

- Description: seconds between checkins
- Required Value: True
- Default Value: 0

#### jitter

- Description: percentage of jitter applied to the interval
- Required Value: False
- Default Value: -1

#### backoff_delay

- Description: seconds at interval 0 without real traffic before backing off
- Required Value: False
- Default Value: 5

#### backoff_seconds

- Description: what to sleep once the backoff delay trips
- Required Value: False
- Default Value: 1



## Usage

```
sleep   (interval: 60, jitter: 20)
```

## MITRE ATT&CK Mapping

- None

## Detailed Summary

Applies to every compiled-in profile and reports a `sleep_info` JSON blob back to Mythic so the
callback's expected checkin window (and therefore Mythic's "is this callback alive" logic) stays correct.
`interval` 0 means "check in as fast as possible", throttled by the backoff settings to avoid burning
the battery and the C2 channel with empty polls.
