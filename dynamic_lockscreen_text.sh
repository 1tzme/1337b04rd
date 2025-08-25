#!/bin/bash
#
# Dynamic Lock Screen Text Changer
# This script changes the lock screen message text dynamically
# Compatible with most Linux distributions using GDM/LightDM/SDDM

# Function to detect the display manager
detect_display_manager() {
    # Check for running processes first
    if pgrep gdm >/dev/null 2>&1; then
        echo "gdm"
        return
    elif pgrep lightdm >/dev/null 2>&1; then
        echo "lightdm"
        return
    elif pgrep sddm >/dev/null 2>&1; then
        echo "sddm"
        return
    fi
    
    # If process check fails, look for installed display managers
    if [ -f "/usr/bin/gdm" ] || [ -f "/usr/bin/gdm3" ] || [ -d "/etc/gdm" ] || [ -d "/etc/gdm3" ]; then
        echo "gdm"
    elif [ -f "/usr/bin/lightdm" ] || [ -d "/etc/lightdm" ]; then
        echo "lightdm"
    elif [ -f "/usr/bin/sddm" ] || [ -d "/etc/sddm" ]; then
        echo "sddm"
    else
        # Check if we're in WSL (Windows Subsystem for Linux)
        if grep -q "Microsoft" /proc/version 2>/dev/null; then
            echo "wsl"
        else
            echo "unknown"
        fi
    fi
}

# Function to set message for GDM (GNOME)
set_gdm_message() {
    local message="$1"
    # Check if gsettings is available
    if command -v gsettings >/dev/null 2>&1; then
        gsettings set org.gnome.login-screen banner-message-text "$message"
        gsettings set org.gnome.login-screen banner-message-enable true
        echo "Set GDM lock screen message to: '$message'"
    else
        echo "Error: gsettings not found. Cannot set GDM message."
        return 1
    fi
}

# Function to set message for LightDM
set_lightdm_message() {
    local message="$1"
    local config_file="/etc/lightdm/lightdm.conf"
    
    if [ -w "$config_file" ]; then
        # Check if greeter-setup-script exists
        if grep -q "greeter-setup-script" "$config_file"; then
            # Create a script to display the message
            echo "#!/bin/bash" > /tmp/lightdm-message.sh
            echo "echo '$message' > /etc/lightdm/motd" >> /tmp/lightdm-message.sh
            chmod +x /tmp/lightdm-message.sh
            
            # Update the config to use our script
            sudo sed -i "s|^greeter-setup-script=.*|greeter-setup-script=/tmp/lightdm-message.sh|" "$config_file"
        else
            # Add the greeter-setup-script line
            echo "greeter-setup-script=/tmp/lightdm-message.sh" | sudo tee -a "$config_file" > /dev/null
            
            # Create the script
            echo "#!/bin/bash" > /tmp/lightdm-message.sh
            echo "echo '$message' > /etc/lightdm/motd" >> /tmp/lightdm-message.sh
            chmod +x /tmp/lightdm-message.sh
        fi
        
        echo "Set LightDM lock screen message to: '$message'"
        echo "You may need to restart LightDM for changes to take effect."
    else
        echo "Error: Cannot write to $config_file. Run script with sudo."
        return 1
    fi
}

# Function to set message for SDDM
set_sddm_message() {
    local message="$1"
    local config_file="/etc/sddm.conf"
    
    if [ ! -f "$config_file" ]; then
        echo "[General]" | sudo tee "$config_file" > /dev/null
    fi
    
    if [ -w "$config_file" ]; then
        # Check if DisplayServer section exists
        if ! grep -q "\[Theme\]" "$config_file"; then
            echo "[Theme]" | sudo tee -a "$config_file" > /dev/null
        fi
        
        # Set or update the welcome message
        if grep -q "^GreetingText=" "$config_file"; then
            sudo sed -i "s|^GreetingText=.*|GreetingText=$message|" "$config_file"
        else
            echo "GreetingText=$message" | sudo tee -a "$config_file" > /dev/null
        fi
        
        echo "Set SDDM lock screen message to: '$message'"
    else
        echo "Error: Cannot write to $config_file. Run script with sudo."
        return 1
    fi
}

# Function to generate random quotes or text
generate_text() {
    local text_source="$1"
    local result=""
    
    case "$text_source" in
        "quotes")
            # Array of quotes
            quotes=(
                "The only way to do great work is to love what you do. - Steve Jobs"
                "Life is what happens when you're busy making other plans. - John Lennon"
                "The future belongs to those who believe in the beauty of their dreams. - Eleanor Roosevelt"
                "Success is not final, failure is not fatal: It is the courage to continue that counts. - Winston Churchill"
                "In the middle of difficulty lies opportunity. - Albert Einstein"
            )
            # Select a random quote
            random_index=$((RANDOM % ${#quotes[@]}))
            result="${quotes[$random_index]}"
            ;;
            
        "time")
            # Time-based message
            hour=$(date +%H)
            if (( hour >= 5 && hour < 12 )); then
                result="Good morning! The time is $(date '+%H:%M')"
            elif (( hour >= 12 && hour < 17 )); then
                result="Good afternoon! The time is $(date '+%H:%M')"
            elif (( hour >= 17 && hour < 22 )); then
                result="Good evening! The time is $(date '+%H:%M')"
            else
                result="It's late! The time is $(date '+%H:%M'). Maybe you should get some rest."
            fi
            ;;
            
        "weather")
            # Placeholder for weather integration
            # Note: This requires additional tools like curl and jq
            if command -v curl >/dev/null 2>&1 && command -v jq >/dev/null 2>&1; then
                # Replace API_KEY with your actual API key
                API_KEY="your_api_key_here"
                # Replace with your city or coordinates
                CITY="London"
                
                weather_data=$(curl -s "http://api.openweathermap.org/data/2.5/weather?q=$CITY&appid=$API_KEY&units=metric")
                if [ $? -eq 0 ]; then
                    temp=$(echo "$weather_data" | jq -r '.main.temp')
                    condition=$(echo "$weather_data" | jq -r '.weather[0].main')
                    result="Current weather: $temp°C, $condition in $CITY"
                else
                    result="Weather information unavailable"
                fi
            else
                result="Weather information requires curl and jq"
            fi
            ;;
            
        "custom")
            # Read from a custom file
            if [ -f "$CUSTOM_TEXT_FILE" ]; then
                # Get a random line from the file
                result=$(shuf -n 1 "$CUSTOM_TEXT_FILE")
            else
                result="Custom text file not found"
            fi
            ;;
            
        *)
            result="Welcome! Today is $(date '+%A, %B %d %Y')"
            ;;
    esac
    
    echo "$result"
}

# Main script logic
display_help() {
    echo "Dynamic Lock Screen Text Changer"
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -t, --text TEXT       Set a specific text message"
    echo "  -s, --source SOURCE   Text source: quotes, time, weather, custom"
    echo "  -f, --file FILE       Custom text file (one message per line)"
    echo "  -i, --interval MINS   Update interval in minutes (for daemon mode)"
    echo "  -d, --daemon          Run as a daemon, updating at intervals"
    echo "  -p, --preview         Preview mode (doesn't require root, doesn't modify system)"
    echo "  -h, --help            Display this help message"
    echo ""
    echo "Examples:"
    echo "  sudo $0 --text \"Welcome to my computer\""
    echo "  sudo $0 --source quotes"
    echo "  sudo $0 --source custom --file /path/to/messages.txt"
    echo "  sudo $0 --source time --interval 10 --daemon"
    echo "  $0 --preview --source quotes     (test without changing system settings)"
}

# Default values
TEXT=""
SOURCE="default"
CUSTOM_TEXT_FILE=""
INTERVAL=60  # Default interval is 60 minutes
DAEMON_MODE=false
PREVIEW_MODE=false

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case "$1" in
        -t|--text)
            TEXT="$2"
            shift 2
            ;;
        -s|--source)
            SOURCE="$2"
            shift 2
            ;;
        -f|--file)
            CUSTOM_TEXT_FILE="$2"
            shift 2
            ;;
        -i|--interval)
            INTERVAL="$2"
            shift 2
            ;;
        -d|--daemon)
            DAEMON_MODE=true
            shift
            ;;
        -p|--preview)
            PREVIEW_MODE=true
            shift
            ;;
        -h|--help)
            display_help
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            display_help
            exit 1
            ;;
    esac
done

# Detect the display manager first (this doesn't require root)
DISPLAY_MANAGER=$(detect_display_manager)

# Check for root privileges if needed based on display manager and operation
if [ "$DISPLAY_MANAGER" == "wsl" ]; then
    echo "Detected Windows Subsystem for Linux (WSL)."
    echo "This script is designed for native Linux systems with display managers."
    echo "It cannot modify lock screen settings in WSL."
    echo ""
    echo "If you're just testing the script, you can use the '--preview' option:"
    echo "  ./dynamic_lockscreen_text.sh --preview --source quotes"
    exit 1
elif [ "$DISPLAY_MANAGER" == "unknown" ]; then
    echo "No supported display manager detected."
    echo "This script works with GDM, LightDM, or SDDM."
    echo ""
    echo "If you're just testing the script, you can use the '--preview' option:"
    echo "  ./dynamic_lockscreen_text.sh --preview --source quotes"
    exit 1
elif ! $DAEMON_MODE && [ "$1" != "-h" ] && [ "$1" != "--help" ] && [ "$PREVIEW_MODE" != "true" ] && [ "$(id -u)" -ne 0 ]; then
    echo "This script requires root privileges to modify $DISPLAY_MANAGER lock screen settings."
    echo "Please run with sudo:"
    echo "  sudo ./dynamic_lockscreen_text.sh $*"
    echo ""
    echo "If you're just testing the script, you can use the '--preview' option:"
    echo "  ./dynamic_lockscreen_text.sh --preview --source quotes"
    exit 1
fi

update_lock_screen() {
    # Generate or use the provided message
    if [ -z "$TEXT" ]; then
        MESSAGE=$(generate_text "$SOURCE")
    else
        MESSAGE="$TEXT"
    fi
    
    # Preview mode just shows the message
    if [ "$PREVIEW_MODE" == "true" ]; then
        echo "============================================="
        echo "PREVIEW MODE - Message that would be displayed:"
        echo "$MESSAGE"
        echo "============================================="
        echo "(No changes were made to system settings)"
        return 0
    fi
    
    # Set the message based on the detected display manager
    case "$DISPLAY_MANAGER" in
        "gdm")
            set_gdm_message "$MESSAGE"
            ;;
        "lightdm")
            set_lightdm_message "$MESSAGE"
            ;;
        "sddm")
            set_sddm_message "$MESSAGE"
            ;;
        *)
            echo "Unsupported display manager or none detected."
            echo "Please run this script on a system with GDM, LightDM, or SDDM."
            exit 1
            ;;
    esac
}

# Run in daemon mode if requested
if $DAEMON_MODE; then
    echo "Starting dynamic lock screen text updater daemon..."
    echo "Update interval: $INTERVAL minutes"
    
    # Convert interval to seconds
    interval_seconds=$((INTERVAL * 60))
    
    # Run in a loop
    while true; do
        update_lock_screen
        sleep "$interval_seconds"
    done
else
    # Run once
    update_lock_screen
fi

exit 0
