export const ehGmail = (email: string) => email.trim().toLowerCase().endsWith("@gmail.com");

// Caixa de outro provedor chega ao Gmail encaminhada: o remetente vira o próprio
// endereço, então ele entra na busca, mas só com mensagem que fala de processo.
export function scriptDoGmail(endereco: string, chave: string, emailDeOrigem: string): string {
  const origem = emailDeOrigem.trim().toLowerCase();
  const daOrigem = ehGmail(origem)
    ? ""
    : ` OR (from:${origem} (jus.br OR intimação OR intimacao OR processo OR movimentação OR movimentacao))`;

  return `// NM — envia os avisos dos tribunais para a plataforma.
// Colado uma vez, roda sozinho. Para desligar, é só apagar o gatilho.

const ENDERECO = '${endereco}';
const CHAVE = '${chave}';

// Quais e-mails interessam. Acrescente outros tribunais entre as aspas,
// separados por OR — o resto da caixa de entrada é ignorado.
const REMETENTES = 'from:(pje.jus.br OR tjba.jus.br OR projudi OR esaj OR eproc OR jus.br)${daOrigem}';

function enviarMovimentacoes() {
  const marcador = GmailApp.getUserLabelByName('NM enviado')
    || GmailApp.createLabel('NM enviado');

  // Últimos 2 dias e ainda não enviados: nada é mandado duas vezes.
  const conversas = GmailApp.search(
    REMETENTES + ' newer_than:2d -label:"NM enviado"', 0, 25
  );

  conversas.forEach(function (conversa) {
    conversa.getMessages().forEach(function (msg) {
      UrlFetchApp.fetch(ENDERECO, {
        method: 'post',
        contentType: 'application/json',
        muteHttpExceptions: true,
        payload: JSON.stringify({
          chave: CHAVE,
          remetente: msg.getFrom(),
          assunto: msg.getSubject(),
          corpo: msg.getPlainBody(),
          html: msg.getBody(),
        }),
      });
    });
    conversa.addLabel(marcador);
  });
}`;
}
