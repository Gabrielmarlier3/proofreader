# Proofreader

[English](README.md) · **Português**

O Proofreader confere o que você digita no navegador e aponta erros de ortografia, gramática e pontuação, cada um com uma explicação curta. Ele roda na sua própria assinatura do Claude, pelo Claude Code, então não tem chave de API para pagar. Funciona em português do Brasil e em inglês.

<p align="center"><img src="docs/images/pt-BR/hero.png" width="784" alt="Um e-mail sendo escrito, com erros sublinhados e um cartão sugerindo “às” no lugar de “as”"></p>

Vermelho é ortografia, laranja é gramática, verde-azulado é pontuação. Clique na palavra sublinhada para ver a correção e o porquê. A ortografia também pode ser corrigida sozinha enquanto você digita; essas palavras ganham um tracejado verde.

## O que você precisa

- Assinatura Claude Pro ou Max, com o [Claude Code](https://code.claude.com/docs/pt/setup) instalado e logado.
- Windows ou Linux. Mac ainda não.
- Chrome, Edge, Brave ou Vivaldi.

## Instalar no computador

São três partes: o Claude Code, um programinha ajudante e a extensão.

### 1. Claude Code

Instale pelo [code.claude.com](https://code.claude.com/docs/pt/setup), abra um terminal, rode `claude` uma vez e entre com a sua conta do Claude.

### 2. O ajudante

Uma extensão de navegador não consegue usar a sua assinatura do Claude sozinha, então um programinha no seu computador faz isso por ela. Baixe na [última versão](https://github.com/Gabrielmarlier3/proofreader/releases/latest):

- **Windows:** baixe o [`proofreader-windows-amd64.exe`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-windows-amd64.exe) e abra. O arquivo ainda não é assinado, então o Windows pode dizer que protegeu o computador: clique em *Mais informações* e depois em *Executar assim mesmo*.
- **Linux:** cole isto num terminal:

  ```
  curl -fsSL https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/install.sh | sh
  ```

Navegadores instalados como Flatpak ou Snap não conseguem abrir o ajudante; o instalador avisa se encontrar um. [Mais sobre o ajudante](docs/helper.md) (em inglês).

### 3. A extensão

Ela ainda não está na Chrome Web Store, então você carrega pelo modo do desenvolvedor. Leva um minuto.

1. Baixe o [`proofreader-extension.zip`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-extension.zip) e descompacte numa pasta que vai ficar onde está. O navegador carrega a extensão dessa pasta, então não apague depois.

   <img src="docs/images/release-extension.png" alt="A página da versão, com o proofreader-extension.zip destacado na lista de arquivos">

2. Digite `chrome://extensions` na barra de endereço (`edge://extensions` no Edge, `brave://extensions` no Brave).
3. Ligue o **Modo do desenvolvedor** (1), clique em **Carregar sem compactação** (2) e escolha a pasta que você descompactou, a que tem o `manifest.json` dentro.

   <img src="docs/images/pt-BR/developer-mode.png" alt="A página de extensões, com a chave Modo do desenvolvedor e o botão Carregar sem compactação marcados como 1 e 2">

   O Proofreader aparece na lista:

   <img src="docs/images/pt-BR/loaded.png" width="448" alt="O cartão do Proofreader na página de extensões, ligado">

4. Clique na peça de quebra-cabeça ao lado da barra de endereço e fixe o Proofreader, para o botão dele ficar à vista.

   <img src="docs/images/pt-BR/pin.png" width="370" alt="O menu de extensões, com o alfinete ao lado do Proofreader destacado">

5. Clique no botão do Proofreader. Quando aparecer **Pronto para corrigir**, acabou. Recarregue as abas que já estavam abertas.

   <img src="docs/images/pt-BR/popup-ready.png" width="460" alt="O botão do Proofreader aberto, mostrando Pronto para corrigir">

Se ele disser que falta o ajudante, volte ao passo 2.

## Como usar

- Escreva em qualquer campo de texto. Uma frase terminada é conferida na hora; a que você ainda está digitando espera uma pausa curta.
- Clique na palavra sublinhada para ver a sugestão e o motivo, e aplique ou ignore.
- A bolinha no canto do campo abre todas as correções de uma vez, e `Alt+Shift+K` também. Corrija uma por uma ou todas juntas.

  <img src="docs/images/pt-BR/list.png" width="640" alt="A lista de correções ao lado do e-mail, com filtros por tipo e o botão Aplicar todas">

- Quer que a ortografia se corrija sozinha? Ligue **Corrigir ortografia sozinho** no botão do Proofreader. Acentos e palavras escritas errado entram direto no texto e ganham um tracejado verde. Passe o mouse em cima para ver o que mudou e, se tinha escrito assim de propósito, clique em **Desfazer**. Gramática e pontuação continuam esperando por você.

  <img src="docs/images/pt-BR/popup-auto-fix.png" width="460" alt="A chave Corrigir ortografia sozinho no botão do Proofreader">

  <img src="docs/images/pt-BR/autofix.png" width="784" alt="“amanhã” corrigido sozinho, com um cartão oferecendo Manter e Desfazer">

No mesmo botão dá para desligar a correção num site ou em todos.

## No celular (Android)

O app de Android mostra uma bolinha com o número de erros ao lado do campo em que você digita, em qualquer app, e sublinha os erros. Toque na bolinha para ver um por um ou corrigir todos.

<p align="center">
  <img src="docs/images/pt-BR/phone-bubble.png" width="360" align="top" alt="Uma mensagem no celular com erros sublinhados e a bolinha mostrando 8">
  <img src="docs/images/pt-BR/phone-panel.png" width="360" align="top" alt="O painel da bolinha mostrando um erro, com Aplicar, Ignorar e Corrigir todos os 8">
</p>

Celular não roda o Claude Code, então o app precisa de **um servidor seu** rodando o `proofreader serve`: um computador em casa ou um servidor pequeno na nuvem, alcançado pela sua rede ou por uma VPN como a Tailscale. [Como montar o servidor](docs/server.md) (em inglês).

1. No celular, baixe o [`proofreader-android.apk`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-android.apk) e abra. O Android pede para permitir instalações pelo navegador. Se o Play Protect avisar que o app é desconhecido, instale mesmo assim.
2. Abra o Proofreader, coloque o endereço e a chave de acesso do seu servidor, toque em **Testar** e depois em **Salvar**.

   <img src="docs/images/pt-BR/phone-settings.png" width="360" alt="A configuração de servidor do app, com um endereço de exemplo">

3. Toque em **Permitir em segundo plano**, para ele continuar conferindo enquanto você usa outros apps.
4. Ligue a bolinha: toque em **Abrir Acessibilidade**, depois em Proofreader em *Apps instalados* (ou *Serviços instalados*), e ative. No Android 13 em diante, se a chave estiver cinza, abra as informações do app, toque em ⋮, escolha **Permitir configurações restritas** e tente de novo.

   <img src="docs/images/pt-BR/phone-accessibility.png" width="360" alt="A página de acessibilidade do Android para o Proofreader, ativada">

5. Reinicie o celular uma vez.

O app também pode ser o corretor ortográfico do celular e corrigir um trecho selecionado pelo menu de texto. [Mais sobre o app de Android](docs/android.md) (em inglês).

## Perguntas

**Custa alguma coisa?** Nada a mais. Ele usa a sua assinatura do Claude, como o Claude Code, e conta nos mesmos limites de uso.

**O que ele envia?** As frases que você escreve em campos de texto, para a Anthropic, pelo seu próprio Claude Code. Ele nunca lê campos de senha, cartão, e-mail ou número, e dá para desligar por site. [Detalhes](docs/how-it-works.md#what-it-reads-and-sends) (em inglês).

**Ele guarda o meu texto?** Não. Para responder frases repetidas mais rápido, ele guarda uma impressão digital de cada uma e as correções encontradas, nunca a frase.

**É da Anthropic?** Não, é um projeto independente.

**Google Docs?** Não funciona: o Docs desenha o texto de um jeito que extensões não conseguem ler.

## Mais

Documentação técnica, em inglês:

- [Como funciona](docs/how-it-works.md)
- [O ajudante](docs/helper.md)
- [Rodar o seu servidor](docs/server.md)
- [O app de Android em detalhe](docs/android.md)
- [Compilar a partir do código](docs/development.md)

Licença MIT, veja [LICENSE](LICENSE).
