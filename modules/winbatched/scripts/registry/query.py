import json
import os
import shutil

BASE_DIR = os.path.dirname(os.path.abspath(__file__))
CONFIG_FILE = os.path.join(BASE_DIR, 'config.json')

TEMPLATES = {
    "Anti-Malware (Persistence)": [
        "HKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Run",
        "HKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\RunOnce",
        "HKEY_LOCAL_MACHINE\\Software\\Microsoft\\Windows\\CurrentVersion\\Run",
        "HKEY_LOCAL_MACHINE\\Software\\Microsoft\\Windows\\CurrentVersion\\RunOnce",
        "HKEY_LOCAL_MACHINE\\Software\\Microsoft\\Windows NT\\CurrentVersion\\Winlogon\\Shell"
    ],
    "System Performance": [
        "HKEY_LOCAL_MACHINE\\Software\\Microsoft\\Windows NT\\CurrentVersion\\Scm",
        "HKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Control\\Session Manager\\Memory Management"
    ],
    "Privacy & Tracking": [
        "HKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Privacy"
    ]
}

def load_config():
    if os.path.exists(CONFIG_FILE):
        with open(CONFIG_FILE, 'r') as f:
            try:
                return json.load(f)
            except json.JSONDecodeError:
                pass
    return {"monitored_keys": [], "interval_seconds": 5, "ignore_list": []}

def save_config(config):
    with open(CONFIG_FILE, 'w') as f:
        json.dump(config, f, indent=4)

def setup_autostart():
    """Adds a shortcut to the Windows Startup folder."""
    import winreg
    try:
        # The most reliable way is to add to the 'Run' key
        key = winreg.OpenKey(winreg.HKEY_CURRENT_USER, r"Software\Microsoft\Windows\CurrentVersion\Run", 0, winreg.KEY_ALL_ACCESS)
        
        # Get absolute path of the folder and create a batch file that runs the monitor
        script_path = os.path.abspath("monitor.py")
        # We use a simple cmd wrapper to run python in background
        cmd = f'python "{script_path}"'
        winreg.SetValueEx(key, "RegyMonitor", 0, winreg.REG_SZ, cmd)
        winreg.CloseKey(key)
        return True
    except Exception as e:
        print(f"Autostart error: {e}")
        return False

def remove_autostart():
    import winreg
    try:
        key = winreg.OpenKey(winreg.HKEY_CURRENT_USER, r"Software\Microsoft\Windows\CurrentVersion\Run", 0, winreg.KEY_ALL_ACCESS)
        winreg.DeleteValue(key, "RegyMonitor")
        winreg.CloseKey(key)
        return True
    except Exception:
        return False

def main():
    print("="*50)
    print("   🌟 RegyMonitor Advanced Control Panel 🌟")
    print("="*50)
    
    config = load_config()
    
    while True:
        print("\nMain Menu:")
        print("1. ➕ Add Registry Key(s)")
        print("2. 📋 List Monitored Keys")
        print("3. 🗑️  Remove Registry Key")
        print("4. ⏱️  Set Check Interval")
        print("5. 🤫 Manage Ignore List (Snooze)")
        print("6. 📦 Apply Security Templates")
        print("7. 🚀 Auto-Start Setup")
        print("8. 🧹 Reset All Settings")
        print("9. 🚪 Exit")
        
        choice = input("\nSelect an option (1-9): ")
        
        if choice == '1':
            print("\nEnter registry paths (one per line). Type 'DONE' when finished.")
            new_keys = []
            while True:
                path = input("> ").strip()
                if path.upper() == 'DONE': break
                if path: new_keys.append(path)
            if new_keys:
                config['monitored_keys'].extend(new_keys)
                config['monitored_keys'] = list(set(config['monitored_keys']))
                save_config(config)
                print(f"\n✅ Added {len(new_keys)} keys!")

        elif choice == '2':
            print("\n--- Currently Monitored Keys ---")
            if not config['monitored_keys']: print("No keys being monitored.")
            for i, key in enumerate(config['monitored_keys'], 1): print(f"{i}. {key}")

        elif choice == '3':
            if not config['monitored_keys']: continue
            for i, key in enumerate(config['monitored_keys'], 1): print(f"{i}. {key}")
            try:
                idx = int(input("\nRemove number: ")) - 1
                if 0 <= idx < len(config['monitored_keys']):
                    config['monitored_keys'].pop(idx)
                    save_config(config)
                    print("\n❌ Removed!")
            except ValueError: pass

        elif choice == '4':
            try:
                config['interval_seconds'] = int(input("\nInterval (sec): "))
                save_config(config)
                print("\n⏱️ Updated!")
            except ValueError: pass

        elif choice == '5':
            print("\n--- Ignore List (Snooze) ---")
            print("Add specific VALUE NAMES that should be ignored (e.g., 'LastVisitTime').")
            current_ignore = config.get('ignore_list', [])
            print(f"Current: {current_ignore}")
            
            val = input("Enter value name to ignore (or 'DONE'): ").strip()
            if val.upper() != 'DONE' and val:
                current_ignore.append(val)
                config['ignore_list'] = list(set(current_ignore))
                save_config(config)
                print("\n🤫 Value snoozed!")

        elif choice == '6':
            print("\n--- Security Templates ---")
            for i, (name, keys) in enumerate(TEMPLATES.items(), 1):
                print(f"{i}. {name}")
            try:
                idx = int(input("\nSelect Template: ")) - 1
                template_name = list(TEMPLATES.keys())[idx]
                keys = TEMPLATES[template_name]
                config['monitored_keys'].extend(keys)
                config['monitored_keys'] = list(set(config['monitored_keys']))
                save_config(config)
                print(f"\n📦 Template '{template_name}' applied!")
            except (ValueError, IndexError): print("\nInvalid selection.")

        elif choice == '7':
            print("\n--- Auto-Start Management ---")
            print("1. Enable Auto-Start on Boot")
            print("2. Disable Auto-Start")
            sub = input("Choice: ")
            if sub == '1':
                if setup_autostart(): print("\n🚀 RegyMonitor will now start with Windows!")
                else: print("\n❌ Failed to set autostart.")
            elif sub == '2':
                if remove_autostart(): print("\n🗑️ Auto-start disabled.")
                else: print("\n❌ Failed to remove autostart.")

        elif choice == '8':
            config = {"monitored_keys": [], "interval_seconds": 5, "ignore_list": []}
            save_config(config)
            print("\n🧹 Reset complete!")

        elif choice == '9':
            break
        else:
            print("\nInvalid choice.")

if __name__ == "__main__":
    main()
