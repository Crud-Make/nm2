import { useState } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { useTestarAtendimento, type TesteAgente, type VersaoDoTeste } from "../api/teste";
import {
  formatarCentavos,
  formatarNumero,
  MENSAGEM_DE_TESTE_MAX,
  mensagemDoErro,
} from "../formatacao";

// códigos do veto (spec 018, cenário 19) na língua do escritório
const VETOS: Record<string, string> = {
  atendimento: "A conversa não estava mais no atendimento automático.",
  janela: "A janela de 24 horas do WhatsApp estava fechada.",
  promessa_juridica: "Prometia resultado, prazo de processo ou honorário fora da tabela.",
  termo_interno: "Usava termo interno do sistema com o cliente.",
  repeticao: "Repetia uma mensagem já enviada na conversa.",
  nega_automatico: "Dizia ser uma pessoa quando o cliente perguntou.",
};

export function PainelDeTeste({ temRascunho }: { temRascunho: boolean }) {
  const testar = useTestarAtendimento();
  const [mensagem, setMensagem] = useState("");
  const [escolha, setEscolha] = useState<VersaoDoTeste>("rascunho");
  const versao: VersaoDoTeste = temRascunho ? escolha : "publicada";
  const valida = mensagem.trim().length > 0 && mensagem.length <= MENSAGEM_DE_TESTE_MAX;

  return (
    <section aria-labelledby="titulo-do-teste" className="space-y-4 border-t border-border pt-6">
      <div className="space-y-1">
        <h2 id="titulo-do-teste" className="font-medium">
          Testar antes de publicar
        </h2>
        <p className="text-sm text-muted-foreground">
          O teste usa o atendimento automático de verdade e gasta. Nada é enviado ao cliente e
          nenhuma conversa ou ficha muda.
        </p>
      </div>
      <form
        className="space-y-3"
        onSubmit={(evento) => {
          evento.preventDefault();
          if (valida) testar.mutate({ mensagem, versao });
        }}
      >
        {temRascunho ? (
          <EscolhaDaVersao escolha={escolha} aoEscolher={setEscolha} />
        ) : (
          <p className="text-sm text-muted-foreground">Testa a versão publicada.</p>
        )}
        <CampoDaMensagem valor={mensagem} aoMudar={setMensagem} />
        <Envio valida={valida} testando={testar.isPending} erro={testar.error} />
      </form>
      {testar.isSuccess && <Resultado teste={testar.data} />}
    </section>
  );
}

interface PropsDoEnvio {
  valida: boolean;
  testando: boolean;
  erro: Error | null;
}

// o teste roda o turno inteiro: pode levar dezenas de segundos
function Envio({ valida, testando, erro }: PropsDoEnvio) {
  return (
    <>
      <div className="flex flex-wrap items-center gap-3">
        <Button type="submit" disabled={!valida || testando}>
          {testando ? "Testando…" : "Testar mensagem"}
        </Button>
        {testando && (
          <p role="status" className="text-sm text-muted-foreground">
            A resposta pode levar até dois minutos.
          </p>
        )}
      </div>
      {erro !== null && !testando && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(erro, ERROS_DO_TESTE)}
        </p>
      )}
    </>
  );
}

interface PropsDaEscolha {
  escolha: VersaoDoTeste;
  aoEscolher: (versao: VersaoDoTeste) => void;
}

function EscolhaDaVersao({ escolha, aoEscolher }: PropsDaEscolha) {
  const opcoes: { valor: VersaoDoTeste; rotulo: string }[] = [
    { valor: "rascunho", rotulo: "Rascunho" },
    { valor: "publicada", rotulo: "Versão publicada" },
  ];
  return (
    <fieldset className="flex flex-wrap items-center gap-x-4 gap-y-1">
      <legend className="sr-only">Versão das instruções</legend>
      {opcoes.map(({ valor, rotulo }) => (
        <label key={valor} className="flex items-center gap-2 text-sm">
          <input
            type="radio"
            name="versao-do-teste"
            value={valor}
            checked={escolha === valor}
            onChange={() => aoEscolher(valor)}
          />
          {rotulo}
        </label>
      ))}
    </fieldset>
  );
}

function CampoDaMensagem({ valor, aoMudar }: { valor: string; aoMudar: (v: string) => void }) {
  return (
    <div className="space-y-1">
      <div className="flex items-baseline justify-between gap-3">
        <Label htmlFor="mensagem-de-teste">Mensagem do cliente</Label>
        <span className="text-xs text-muted-foreground tabular-nums">
          {formatarNumero(valor.length)} / {formatarNumero(MENSAGEM_DE_TESTE_MAX)}
        </span>
      </div>
      <textarea
        id="mensagem-de-teste"
        maxLength={MENSAGEM_DE_TESTE_MAX}
        rows={3}
        placeholder="Como o cliente escreveria, por exemplo: quanto custa um divórcio?"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

function Resultado({ teste }: { teste: TesteAgente }) {
  const nada = teste.respostas.length === 0 && teste.passaria === undefined;
  return (
    <div aria-label="Resultado do teste" className="space-y-4">
      {teste.respostas.length > 0 && (
        <div className="space-y-2">
          <h3 className="text-sm font-medium">Sairia ao cliente</h3>
          <ol className="space-y-2">
            {teste.respostas.map((resposta, i) => (
              <li
                // a ordem é a do envio e a lista não muda depois de pronta
                key={i}
                className="max-w-prose rounded-lg border border-border bg-card px-3 py-2 text-sm whitespace-pre-wrap"
              >
                {resposta}
              </li>
            ))}
          </ol>
        </div>
      )}
      {teste.passaria !== undefined && (
        <p className="text-sm">
          <span className="font-medium">Passaria ao advogado:</span> {teste.passaria}
        </p>
      )}
      {nada && <p className="text-sm text-muted-foreground">Nenhuma mensagem sairia ao cliente.</p>}
      {teste.vetos.length > 0 && <Vetos codigos={teste.vetos} />}
      <p className="text-xs text-muted-foreground tabular-nums">
        {formatarNumero(teste.tokensEntrada)} tokens de entrada ·{" "}
        {formatarNumero(teste.tokensSaida)} de saída · custo {formatarCentavos(teste.custoCentavos)}
      </p>
    </div>
  );
}

function Vetos({ codigos }: { codigos: string[] }) {
  return (
    <div className="space-y-1">
      <h3 className="text-sm font-medium">Barrado antes de sair</h3>
      <ol className="list-decimal space-y-1 pl-5 text-sm text-texto-2">
        {codigos.map((codigo, i) => (
          // o mesmo veto pode barrar mais de uma tentativa; a posição é a identidade
          <li key={`${i}-${codigo}`}>{VETOS[codigo] ?? codigo}</li>
        ))}
      </ol>
    </div>
  );
}

// o 409 traz no title o motivo (sem rascunho, atendimento sem configuração); 503 e 429 têm texto da tela
const ERROS_DO_TESTE = {
  padrao: "Não foi possível testar. Tente de novo.",
  porStatus: {
    400: `A mensagem precisa ter de 1 a ${formatarNumero(MENSAGEM_DE_TESTE_MAX)} caracteres.`,
    429: "Muitos testes em pouco tempo. Espere um minuto e tente de novo.",
    503: "O atendimento automático não respondeu; tente de novo em instantes.",
  },
};
