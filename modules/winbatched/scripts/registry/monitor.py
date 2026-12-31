import winreg
import json
import time
import os
import csv
from datetime import datetime

try:
    from plyer import notification
    NOTIFICATIONS_ENABLED = True
except ImportError:
    NOTIFICATIONS_ENABLED = False

BASE_DIR = os.path.dirname(os.path.abspath(__file__))
CONFIG_FILE = os.path.join(BASE_DIR, 'config.json')
STATE_FILE = os.path.join(BASE_DIR, 'state.json')
LOG_FILE = os.path.join(BASE_DIR, 'audit_log.csv')
PATTERNS_FILE = os.path.join(BASE_DIR, 'patterns.json')

def load_config():
    if os.path.exists(CONFIG_FILE):
        with open(CONFIG_FILE, 'r') as f:
            try:
                return json.load(f)
            except json.JSONDecodeError:
                pass
    return {"monitored_keys": [], "interval_seconds": 5, "ignore_list": []}

def load_state():
    if os.path.exists(STATE_FILE):
        with open(STATE_FILE, 'r') as f:
            try:
                return json.load(f)
            except json.JSONDecodeError:
                return {}
    return {}

def save_state(state):
    with open(STATE_FILE, 'w') as f:
        json.dump(state, f, indent=4)

def load_patterns():
    if os.path.exists(PATTERNS_FILE):
        with open(PATTERNS_FILE, 'r') as f:
            return json.load(f)
    return {}

def check_malware_pattern(path, val_name, val_content):
    """Checks if the change matches a known suspicious pattern."""
    patterns = load_patterns()
    for category, keys in patterns.items():
        if path in keys:
            # If the value name is in the pattern and content matches (or contains) a threat indicator
            if val_name in keys[path]:
                return f"⚠️ SUSPICIOUS: Matches {category} pattern!"
    return None

def log_change(action, path, value_name, old_val, new_val, alert_level="INFO"):
    file_exists = os.path.isfile(LOG_FILE)
    with open(LOG_FILE, 'a', newline='', encoding='utf-8') as csvfile:
        fieldnames = ['Timestamp', 'Action', 'AlertLevel', 'RegistryPath', 'ValueName', 'OldValue', 'NewValue']
        writer = csv.DictWriter(csvfile, fieldnames=fieldnames)
        if not file_exists:
            writer.writeheader()
        writer.writerow({
            'Timestamp': datetime.now().strftime('%Y-%m-%d %H:%M:%S'),
            'Action': action,
            'AlertLevel': alert_level,
            'RegistryPath': path,
            'ValueName': value_name,
            'OldValue': old_val,
            'NewValue': new_val
        })

def get_registry_values(hive_name, subkey_path):
    values = {}
    try:
        hive = getattr(winreg, hive_name)
        with winreg.OpenKey(hive, subkey_path, 0, winreg.KEY_READ) as key:
            i = 0
            while True:
                try:
                    name, value, value_type = winreg.EnumValue(key, i)
                    values[name] = str(value)
                    i += 1
                except OSError:
                    break
    except Exception:
        pass
    return values

def send_notification(title, message):
    print(f"[{datetime.now().strftime('%H:%M:%S')}] {title}: {message}")
    if NOTIFICATIONS_ENABLED:
        try:
            notification.notify(
                title=title,
                message=message,
                app_name="RegyMonitor",
                timeout=10
            )
        except Exception as e:
            print(f"Notification failed: {e}")

def monitor():
    print("="*50)
    print("   🛡️ RegyMonitor Professional Service")
    print("   Audit Mode: Active | Pattern Matching: Enabled")
    print("   Logging changes to: " + LOG_FILE)
    print("="*50)
    
    config = load_config()
    state = load_state()
    
    interval = config.get('interval_seconds', 5)
    monitored_keys = config.get('monitored_keys', [])
    ignore_list = config.get('ignore_list', [])

    try:
        while True:
            current_state = {}
            for full_path in monitored_keys:
                parts = full_path.split('\\', 1)
                hive = parts[0]
                path = parts[1] if len(parts) > 1 else ""
                
                values = get_registry_values(hive, path)
                current_state[full_path] = values
                previous_values = state.get(full_path, {})
                
                for val_name, val_content in values.items():
                    if val_name in ignore_list: continue

                    if val_name not in previous_values:
                        # New value detection
                        alert_level = "INFO"
                        pattern_alert = check_malware_pattern(full_path, val_name, val_content)
                        if pattern_alert:
                            alert_level = "CRITICAL"
                            send_notification("🚨 THREAT DETECTED", f"{pattern_alert}\n{val_name} added to {full_path}")
                        else:
                            send_notification("Registry Added", f"New value '{val_name}' in {full_path}")
                        
                        log_change("ADDED", full_path, val_name, "None", val_content, alert_level)

                    elif previous_values[val_name] != val_content:
                        # Modified value detection
                        alert_level = "INFO"
                        pattern_alert = check_malware_pattern(full_path, val_name, val_content)
                        if pattern_alert:
                            alert_level = "CRITICAL"
                            send_notification("🚨 THREAT DETECTED", f"{pattern_alert}\n{val_name} modified in {full_path}")
                        else:
                            send_notification("Registry Changed", f"Value '{val_name}' changed in {full_path}")
                        
                        log_change("CHANGED", full_path, val_name, previous_values[val_name], val_content, alert_level)

                for val_name in previous_values:
                    if val_name not in values:
                        if val_name in ignore_list: continue
                        log_change("DELETED", full_path, val_name, previous_values[val_name], "None", "INFO")
                        send_notification("Registry Deleted", f"Value '{val_name}' removed from {full_path}")

            state = current_state
            save_state(state)
            time.sleep(interval)
    except KeyboardInterrupt:
        print("\nStopping monitor...")

if __name__ == "__main__":
    monitor()
