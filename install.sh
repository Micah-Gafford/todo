go build -o todo
chmod +x todo

if [ -d "/usr/local/bin" ] && [ -w "/usr/loca/bin" ]; then
  mv todo "/usr/local/bin"
  echo "Placing todo in /usr/local/bin"
elif [ -d "$HOME/.local/bin" ] && [ -w "$HOME/.local/bin" ]; then
  mv todo "$HOME/.local/bin"
  echo "Placing todo in $HOME/.local/bin"
else
  echo "Could not find a suitable location to install todo. Place todo somewhere on your path to use."
fi
