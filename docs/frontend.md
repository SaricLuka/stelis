# Terminal UI

Open `/web/` on your Stelis server or launch the native terminal UI. For a local
installation, use [http://127.0.0.1:3611/web/](http://127.0.0.1:3611/web/).
Reloading the browser tab clears your login but keeps your preferences.

Choose **Register** to create an account, then **Login**. Press **Ctrl+X** to open
commands. Type part of a name, use ↑ or ↓ to select it and press **Enter**.
**Esc** goes back. **Ctrl+X** closes the command menu.

## First chat

On **Chats**, open `/connection` → **New connection**. Choose a provider and name
the connection. If you enter an API key, supply your Stelis password to encrypt it.
Use `/default-chat` to choose that connection and a model.

```mermaid
sequenceDiagram
    actor User
    participant UI as Stelis
    participant AI as AI provider
    User->>UI: Log in and save a connection
    User->>UI: Choose a default model
    User->>UI: Start a new chat and send a message
    UI->>AI: Request a reply
    AI-->>UI: Return the reply
    UI-->>User: Display the conversation
```

Select **+ start new chat** or open a saved chat. **Enter** sends a message.
**Esc** returns to the list and discards an unsent draft. From the list,
press **Esc** and confirm to log out. **Ctrl+C** quits and keeps your session.

## Commands

| Command | Where | Action |
| --- | --- | --- |
| `/help` | Any screen | Show help for one command or all available commands. |
| `/theme` | Any screen | Switch between the Stelis and high-contrast themes. |
| `/footer` | Any screen | Show or hide keyboard shortcuts. |
| `/connection` | Chats or open chat | Create, edit or delete a connection and manage its API key. |
| `/default-chat` | Chats | Set the connection and model for new chats. |
| `/chat` | Chats | Select saved chats with Space and confirm deletion. |
| `/provider` | Open chat | Switch connections for this chat, then select a model. |
| `/model` | Open chat | Pick a model or enter its ID manually. |

**Switching providers** sends the conversation history to the new provider with
your next message. **Deleting a connection** permanently deletes its chats and messages.

## Admin commands

On **Chats**, press **Ctrl+X** and wait for **user 1/2**. Press → to open
**admin 2/2** or ← to return. Only admins see this second page.

| Command | Action |
| --- | --- |
| `/users` | Select an account to revoke sessions, change its role or delete it. Confirm each change. |
| `/add-provider` | Select a protocol and enter a name and base URL. Everyone can then choose this provider in `/connection`. |

```mermaid
sequenceDiagram
    actor Admin
    participant UI as Stelis
    Admin->>UI: Log in and open admin commands
    alt Manage access
        Admin->>UI: Open /users and select an account
        Admin->>UI: Choose a role and confirm
        UI-->>Admin: Confirm the role change
    else Add a provider
        Admin->>UI: Open /add-provider and submit details
        UI-->>Admin: Confirm the new provider
    end
```
