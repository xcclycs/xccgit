// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

interface ChatMessage {
  role: 'user' | 'assistant';
  content: string;
}

interface RepoInfo {
  id: number;
  fullName: string;
}

function getEffectiveApiKey(): string {
  return (window as any).__GITEA_AI_API_KEY || '';
}

function getEffectiveBaseUrl(): string {
  return (window as any).__GITEA_AI_BASE_URL || '';
}

function getEffectiveModel(): string {
  return (window as any).__GITEA_AI_MODEL || 'gpt-4o';
}

class AIAssistant {
  private container: HTMLElement;
  private window: HTMLElement | null = null;
  private fab: HTMLElement;
  private messages: ChatMessage[] = [];
  private isLoading = false;
  private isOpen = false;
  private messagesEl: HTMLElement | null = null;
  private inputEl: HTMLTextAreaElement | null = null;
  private currentRepo: RepoInfo | undefined;

  constructor() {
    this.currentRepo = (window as any).__CURRENT_REPO as RepoInfo | undefined;
    this.container = document.createElement('div');
    this.container.className = 'gitea-ai-assistant-container';
    document.body.appendChild(this.container);

    this.fab = this.createFAB();
    this.container.appendChild(this.fab);
  }

  private createFAB(): HTMLElement {
    const btn = document.createElement('button');
    btn.className = 'gitea-ai-assistant-fab';
    btn.title = 'Open AI Assistant';
    btn.textContent = '\u{1F916}';
    btn.addEventListener('click', () => this.toggle());
    return btn;
  }

  private createWindow(): HTMLElement {
    const win = document.createElement('div');
    win.className = 'gitea-ai-assistant-window';

    // Header
    const header = document.createElement('div');
    header.className = 'gitea-ai-assistant-header';
    const titleSpan = document.createElement('span');
    titleSpan.textContent = 'Gitea AI Assistant';
    header.appendChild(titleSpan);
    if (this.currentRepo) {
      const repoInfo = document.createElement('small');
      repoInfo.textContent = ` \u2022 ${this.currentRepo.fullName}`;
      header.appendChild(repoInfo);
    }
    const actions = document.createElement('div');
    actions.className = 'gitea-ai-actions';
    const clearBtn = document.createElement('button');
    clearBtn.className = 'gitea-ai-clear';
    clearBtn.title = 'Clear chat';
    clearBtn.textContent = '\u{1F5D1}';
    clearBtn.addEventListener('click', () => this.clearChat());
    actions.appendChild(clearBtn);
    const closeBtn = document.createElement('button');
    closeBtn.className = 'gitea-ai-close';
    closeBtn.title = 'Close';
    closeBtn.textContent = '\u00D7';
    closeBtn.addEventListener('click', () => this.toggle());
    actions.appendChild(closeBtn);
    header.appendChild(actions);
    win.appendChild(header);

    // Messages
    this.messagesEl = document.createElement('div');
    this.messagesEl.className = 'gitea-ai-assistant-messages';
    this.renderWelcome();
    win.appendChild(this.messagesEl);

    // Input
    const inputArea = document.createElement('div');
    inputArea.className = 'gitea-ai-assistant-input';
    this.inputEl = document.createElement('textarea');
    this.inputEl.placeholder = 'Type your message... (Enter to send, Shift+Enter for new line)';
    this.inputEl.addEventListener('keydown', (e) => this.handleKeyDown(e));
    inputArea.appendChild(this.inputEl);
    const sendBtn = document.createElement('button');
    sendBtn.className = 'gitea-ai-send';
    sendBtn.textContent = '\u27A4';
    sendBtn.addEventListener('click', () => this.sendMessage());
    inputArea.appendChild(sendBtn);
    this.updateSendButton(sendBtn);
    this.inputEl.addEventListener('input', () => this.updateSendButton(sendBtn));
    win.appendChild(inputArea);

    return win;
  }

  private updateSendButton(btn: HTMLButtonElement) {
    btn.disabled = !this.inputEl?.value.trim() || this.isLoading;
  }

  private renderWelcome() {
    if (!this.messagesEl) return;
    this.messagesEl.innerHTML = '';
    const welcome = document.createElement('div');
    welcome.className = 'gitea-ai-welcome';
    welcome.innerHTML = `
      <h3>\u{1F44B} Welcome to Gitea AI Assistant</h3>
      <p>Ask me anything about your repository, files, or code. I can help you:</p>
      <ul>
        <li>\u2022 Explain code and suggest improvements</li>
        <li>\u2022 Generate documentation</li>
        <li>\u2022 Help debug issues</li>
        <li>\u2022 Answer questions about your project</li>
      </ul>
    `;
    this.messagesEl.appendChild(welcome);
  }

  private renderMessages() {
    if (!this.messagesEl) return;
    this.messagesEl.innerHTML = '';

    for (const msg of this.messages) {
      const msgDiv = document.createElement('div');
      msgDiv.className = `gitea-ai-message ${msg.role}`;
      const contentDiv = document.createElement('div');
      contentDiv.className = 'gitea-ai-message-content';
      contentDiv.textContent = msg.content;
      msgDiv.appendChild(contentDiv);
      this.messagesEl.appendChild(msgDiv);
    }

    if (this.isLoading) {
      const loadingDiv = document.createElement('div');
      loadingDiv.className = 'gitea-ai-message assistant';
      const contentDiv = document.createElement('div');
      contentDiv.className = 'gitea-ai-message-content';
      const typingSpan = document.createElement('span');
      typingSpan.className = 'gitea-ai-typing';
      typingSpan.textContent = '...';
      contentDiv.appendChild(typingSpan);
      loadingDiv.appendChild(contentDiv);
      this.messagesEl.appendChild(loadingDiv);
    }

    this.messagesEl.scrollTop = this.messagesEl.scrollHeight;
  }

  private async sendMessage() {
    if (!this.inputEl || !this.inputEl.value.trim() || this.isLoading) return;

    const userMessage: ChatMessage = {
      role: 'user',
      content: this.inputEl.value.trim(),
    };

    this.messages.push(userMessage);
    this.inputEl.value = '';
    this.isLoading = true;
    this.renderMessages();
    this.updateSendButton(this.container.querySelector('.gitea-ai-send') as HTMLButtonElement);

    try {
      const apiKey = getEffectiveApiKey();
      const baseUrl = getEffectiveBaseUrl();
      const model = getEffectiveModel();

      if (!apiKey) {
        this.messages.push({
          role: 'assistant',
          content: 'No AI API key configured. Please configure it in Settings \u2192 AI.',
        });
        this.isLoading = false;
        this.renderMessages();
        return;
      }

      const apiEndpoint = baseUrl.endsWith('/v1') ? `${baseUrl}/chat/completions` : `${baseUrl}/v1/chat/completions`;

      const response = await fetch(apiEndpoint, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${apiKey}`,
        },
        body: JSON.stringify({
          model: model,
          messages: this.messages.map((m) => ({
            role: m.role,
            content: m.content,
          })),
          stream: true,
        }),
      });

      if (!response.ok) {
        const error = await response.text();
        throw new Error(`API request failed: ${response.status} ${error}`);
      }

      const assistantMsg: ChatMessage = { role: 'assistant', content: '' };
      this.messages.push(assistantMsg);
      this.renderMessages();

      const reader = response.body?.getReader();
      const decoder = new TextDecoder();

      if (reader) {
        while (true) {
          const { done, value } = await reader.read();
          if (done) break;

          const chunk = decoder.decode(value);
          const lines = chunk.split('\n');

          for (const line of lines) {
            if (line.startsWith('data: ')) {
              const data = line.slice(6);
              if (data === '[DONE]') continue;
              try {
                const parsed = JSON.parse(data);
                const delta = parsed.choices[0]?.delta?.content;
                if (delta) {
                  assistantMsg.content += delta;
                  this.renderMessages();
                }
              } catch {
                // ignore parsing errors
              }
            }
          }
        }
      }
    } catch (err) {
      this.messages.push({
        role: 'assistant',
        content: `Error: ${(err as Error).message}`,
      });
    } finally {
      this.isLoading = false;
      this.renderMessages();
    }
  }

  private handleKeyDown(e: KeyboardEvent) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      this.sendMessage();
    }
  }

  private clearChat() {
    this.messages = [];
    this.renderWelcome();
  }

  private toggle() {
    this.isOpen = !this.isOpen;
    if (this.isOpen) {
      this.showWindow();
      this.fab.classList.add('hidden');
    } else {
      this.hideWindow();
      this.fab.classList.remove('hidden');
    }
  }

  private showWindow() {
    if (!this.window) {
      this.window = this.createWindow();
    }
    this.container.insertBefore(this.window, this.fab);
  }

  private hideWindow() {
    if (this.window) {
      this.window.remove();
    }
  }
}

export function initAIAssistant() {
  const hasApi = !!getEffectiveApiKey();
  if (!hasApi) return;

  new AIAssistant();
}