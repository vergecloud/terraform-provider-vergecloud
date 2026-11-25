#!/bin/bash

# GPG Key Setup Script for Terraform Registry Publishing
# This script helps you generate and configure GPG keys for signing releases

set -e

echo "🔐 GPG Key Setup for Terraform Registry Publishing"
echo "=================================================="
echo ""

# Check if GPG is installed
if ! command -v gpg &> /dev/null; then
    echo "❌ GPG is not installed. Please install GPG first:"
    echo "   macOS: brew install gnupg"
    echo "   Ubuntu/Debian: sudo apt-get install gnupg"
    echo "   CentOS/RHEL: sudo yum install gnupg"
    exit 1
fi

echo "✅ GPG is installed: $(gpg --version | head -n1)"
echo ""

# Function to generate a new GPG key
generate_key() {
    echo "🔑 Generating a new GPG key..."
    echo ""
    echo "Please provide the following information:"
    
    read -p "Full Name: " full_name
    read -p "Email Address: " email
    
    echo ""
    echo "Generating GPG key with the following details:"
    echo "Name: $full_name"
    echo "Email: $email"
    echo ""
    
    # Create GPG key generation script
    cat > /tmp/gpg-gen-key << EOF
%echo Generating GPG key for Terraform Registry
Key-Type: RSA
Key-Length: 4096
Subkey-Type: RSA
Subkey-Length: 4096
Name-Real: $full_name
Name-Email: $email
Expire-Date: 0
Passphrase: 
%commit
%echo GPG key generation complete
EOF

    echo "⚠️  You will be prompted to enter a passphrase. Please use a strong passphrase and remember it!"
    echo "   This passphrase will be needed for the PASSPHRASE GitHub secret."
    echo ""
    read -p "Press Enter to continue..."
    
    gpg --batch --generate-key /tmp/gpg-gen-key
    rm /tmp/gpg-gen-key
    
    echo ""
    echo "✅ GPG key generated successfully!"
}

# Function to list existing keys
list_keys() {
    echo "📋 Existing GPG keys:"
    echo ""
    gpg --list-secret-keys --keyid-format LONG
    echo ""
}

# Function to export keys
export_keys() {
    echo "📤 Exporting GPG keys..."
    echo ""
    
    # List keys and let user choose
    echo "Available keys:"
    gpg --list-secret-keys --keyid-format LONG | grep -E "(sec|uid)" | nl
    echo ""
    
    read -p "Enter the Key ID (the part after 'rsa4096/' in the sec line): " key_id
    
    if [ -z "$key_id" ]; then
        echo "❌ No key ID provided"
        return 1
    fi
    
    echo ""
    echo "Exporting keys for Key ID: $key_id"
    echo ""
    
    # Export public key
    echo "📋 Public Key (add this to Terraform Registry):"
    echo "=============================================="
    gpg --armor --export "$key_id" | tee public_key.asc
    echo ""
    echo "✅ Public key saved to: public_key.asc"
    echo ""
    
    # Export private key
    echo "🔒 Private Key (add this to GitHub Secrets as GPG_PRIVATE_KEY):"
    echo "=============================================================="
    echo "⚠️  This is sensitive information. Handle with care!"
    echo ""
    gpg --armor --export-secret-keys "$key_id" | tee private_key.asc
    echo ""
    echo "✅ Private key saved to: private_key.asc"
    echo ""
    
    # Security reminder
    echo "🔐 Security Reminders:"
    echo "====================="
    echo "1. Copy the private key content to GitHub Secrets as 'GPG_PRIVATE_KEY'"
    echo "2. Copy the public key content to Terraform Registry Signing Keys"
    echo "3. Delete the private_key.asc file after copying: rm private_key.asc"
    echo "4. Keep the public_key.asc file for reference"
    echo "5. Remember your passphrase - you'll need it for the 'PASSPHRASE' GitHub secret"
    echo ""
}

# Function to verify key setup
verify_setup() {
    echo "🔍 Verifying GPG key setup..."
    echo ""
    
    read -p "Enter your Key ID to verify: " key_id
    
    if [ -z "$key_id" ]; then
        echo "❌ No key ID provided"
        return 1
    fi
    
    # Test signing
    echo "Testing signing capability..."
    echo "test" | gpg --armor --detach-sign --local-user "$key_id" > test.sig
    
    if [ $? -eq 0 ]; then
        echo "✅ Signing test successful"
        rm test.sig
    else
        echo "❌ Signing test failed"
        return 1
    fi
    
    # Show key details
    echo ""
    echo "📋 Key Details:"
    gpg --list-keys --keyid-format LONG "$key_id"
    echo ""
    echo "✅ GPG key verification complete"
}

# Main menu
while true; do
    echo "What would you like to do?"
    echo "1. Generate a new GPG key"
    echo "2. List existing GPG keys"
    echo "3. Export GPG keys for GitHub/Registry"
    echo "4. Verify GPG key setup"
    echo "5. Exit"
    echo ""
    read -p "Choose an option (1-5): " choice
    
    case $choice in
        1)
            generate_key
            ;;
        2)
            list_keys
            ;;
        3)
            export_keys
            ;;
        4)
            verify_setup
            ;;
        5)
            echo "👋 Goodbye!"
            exit 0
            ;;
        *)
            echo "❌ Invalid option. Please choose 1-5."
            ;;
    esac
    
    echo ""
    echo "----------------------------------------"
    echo ""
done
