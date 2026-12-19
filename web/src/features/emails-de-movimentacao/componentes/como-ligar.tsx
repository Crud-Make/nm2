import { useState } from "react";

import { Button } from "@/ui/button";

function Passo(p: { numero: number; titulo: string; children: React.ReactNode }) {
  return (
    <li className="flex gap-3">
      <span className="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-muted text-xs font-semibold tabular-nums">
        {p.numero}
      </span>
      <div className="min-w-0 space-y-1 text-sm text-muted-foreground">
        <p className="font-medium text-foreground">{p.titulo}</p>
        {p.children}
      </div>
    </li>
  );
}

// passo a passo da regra de encaminhamento; no NM 2.0 tudo cai no Outlook já conectado
export function ComoLigar(p: { emailOrigem: string; encaminharPara: string | null }) {
  const [copiado, setCopiado] = useState(false);
  const copiar = async (texto: string) => {
    try {
      await navigator.clipboard.writeText(texto);
      setCopiado(true);
      setTimeout(() => setCopiado(false), 2000);
    } catch {
      setCopiado(false);
    }
  };

  if (p.encaminharPara === null) {
    return (
      <p role="alert" className="text-sm text-atencao">
        Conecte o Outlook do escritório em Conexões: é para ele que os avisos são encaminhados.
      </p>
    );
  }
  const destino = p.encaminharPara;
  return (
    <ol className="space-y-4 rounded-xl border p-4">
      <Passo numero={1} titulo={`Abra as regras de ${p.emailOrigem}`}>
        <p>
          No Outlook/Hotmail: engrenagem no canto superior direito → Email → Regras → Adicionar nova
          regra.
        </p>
        <p>
          No Gmail: engrenagem → Ver todas as configurações → Encaminhamento e POP/IMAP → Adicionar
          um endereço de encaminhamento, com o endereço do passo 3. O Gmail manda um código de
          confirmação para esse endereço: ele chega no Outlook do escritório, e quem tem acesso a
          ele confirma o link ou passa o código. Confirmado, crie em Filtros e endereços bloqueados
          um filtro com os remetentes dos tribunais e a ação Encaminhar para esse endereço.
        </p>
      </Passo>
      <Passo numero={2} titulo="Filtre pelos remetentes dos tribunais">
        <p>
          Na condição De, o Outlook exige o endereço completo de quem envia (ex.:
          naoresponda@tjba.jus.br). Abra um aviso que você já recebeu, copie o remetente, cole e
          aperte Enter. Cada tribunal manda de um endereço: repita em Adicionar outra condição.
        </p>
      </Passo>
      <Passo numero={3} titulo="Encaminhe para o Outlook do escritório">
        <p>Na ação, escolha Encaminhar para e cole este endereço:</p>
        <div className="flex items-center gap-2">
          <code className="min-w-0 flex-1 truncate rounded-lg bg-muted px-2 py-1 text-xs">
            {destino}
          </code>
          <Button
            variante="contorno"
            className="h-7 px-2 text-xs"
            onClick={() => void copiar(destino)}
          >
            {copiado ? "Copiado" : "Copiar"}
          </Button>
        </div>
      </Passo>
      <Passo numero={4} titulo="Pronto, e como conferir">
        <p>
          Todo aviso encaminhado vira movimentação com o responsável desta caixa. Esta linha passa a
          mostrar quantos avisos chegaram e quando foi o último.
        </p>
      </Passo>
    </ol>
  );
}
