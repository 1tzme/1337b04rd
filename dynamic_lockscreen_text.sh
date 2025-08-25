#!/bin/bash
#
# Dynamic Lock Screen Text Changer
# This script changes the lock screen message text dynamically
# Compatible with most Linux distributions using GDM/LightDM/SDDM

# Function to detect the display manager
detect_display_manager() {
    if pgrep gdm >/dev/null; then
        echo "gdm"
    elif pgrep lightdm >/dev/null; then
        echo "lightdm"
    elif pgrep sddm >/dev/null; then
        echo "sddm"
    else
        echo "unknown"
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
    echo "  -h, --help            Display this help message"
    echo ""
    echo "Examples:"
    echo "  $0 --text \"Welcome to my computer\""
    echo "  $0 --source quotes"
    echo "  $0 --source custom --file /path/to/messages.txt"
    echo "  $0 --source time --interval 10 --daemon"
}

# Default values
TEXT=""
SOURCE="default"
CUSTOM_TEXT_FILE=""
INTERVAL=60  # Default interval is 60 minutes
DAEMON_MODE=false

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

# Check for root privileges if not in daemon mode or just showing help
if ! $DAEMON_MODE && [ "$1" != "-h" ] && [ "$1" != "--help" ] && [ "$(id -u)" -ne 0 ]; then
    echo "This script requires root privileges to modify lock screen settings."
    echo "Please run with sudo."
    exit 1
fi

# Detect the display manager
DISPLAY_MANAGER=$(detect_display_manager)

update_lock_screen() {
    # Generate or use the provided message
    if [ -z "$TEXT" ]; then
        MESSAGE=$(generate_text "$SOURCE")
    else
        MESSAGE="$TEXT"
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
