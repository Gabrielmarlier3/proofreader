package main

type messages struct {
	title, claude, noClaude, subscription, noLogin, apiLogin, placed, browsers, noBrowsers, sandboxed, next, reload, failed,
	removed, removedFrom, nothing, notInstalled, statusInstalled, pressEnter string
}

var texts = map[string]messages{
	"pt": {
		title:           "Proofreader %s",
		claude:          "Claude Code: %s",
		noClaude:        "Não achei o Claude Code. Instale por https://code.claude.com/docs/en/setup e rode o instalador de novo, ou passe --claude com o caminho dele.",
		subscription:    "Login: assinatura do Claude (%s)",
		noLogin:         "O Claude Code não está logado. Rode claude no terminal, entre com a sua conta do Claude (Pro ou Max) e pronto: não precisa instalar de novo.",
		apiLogin:        "O Claude Code está logado de outro jeito (%s). O Proofreader só usa a assinatura do Claude: rode claude, use /login e entre com a conta do Claude.",
		placed:          "Ajudante instalado em %s",
		browsers:        "Registrado em: %s",
		noBrowsers:      "Nenhum navegador encontrado (Chrome, Brave, Edge, Chromium ou Vivaldi). Abra o navegador uma vez e rode o instalador de novo.",
		sandboxed:       "Navegadores em Flatpak ou Snap não conseguem abrir o ajudante: %s",
		next:            "Falta a extensão: abra a página de extensões do navegador (chrome://extensions, brave://extensions ou edge://extensions), ligue o modo do desenvolvedor, clique em \"Carregar sem compactação\" e escolha a pasta da extensão.",
		reload:          "Se o navegador já estava aberto, recarregue as abas em que vai escrever.",
		failed:          "A instalação falhou: %v",
		removed:         "Proofreader removido deste computador.",
		removedFrom:     "Tirado de: %s",
		nothing:         "Não havia nada instalado.",
		notInstalled:    "O Proofreader não está instalado. Rode o instalador.",
		statusInstalled: "Instalado em %s",
		pressEnter:      "Aperte Enter para fechar.",
	},
	"en": {
		title:           "Proofreader %s",
		claude:          "Claude Code: %s",
		noClaude:        "Claude Code was not found. Install it from https://code.claude.com/docs/en/setup and run the installer again, or pass --claude with its path.",
		subscription:    "Login: Claude subscription (%s)",
		noLogin:         "Claude Code is not signed in. Run claude in a terminal and sign in with your Claude account (Pro or Max); there is no need to install again.",
		apiLogin:        "Claude Code is signed in another way (%s). Proofreader only uses a Claude subscription: run claude, use /login and sign in with your Claude account.",
		placed:          "Helper installed at %s",
		browsers:        "Registered in: %s",
		noBrowsers:      "No browser found (Chrome, Brave, Edge, Chromium or Vivaldi). Open your browser once and run the installer again.",
		sandboxed:       "Browsers installed as Flatpak or Snap cannot start the helper: %s",
		next:            "Now the extension: open the browser's extensions page (chrome://extensions, brave://extensions or edge://extensions), turn on developer mode, click \"Load unpacked\" and pick the extension folder.",
		reload:          "If the browser was already open, reload the tabs you will type in.",
		failed:          "The installation failed: %v",
		removed:         "Proofreader was removed from this computer.",
		removedFrom:     "Removed from: %s",
		nothing:         "Nothing was installed.",
		notInstalled:    "Proofreader is not installed. Run the installer.",
		statusInstalled: "Installed at %s",
		pressEnter:      "Press Enter to close.",
	},
}
