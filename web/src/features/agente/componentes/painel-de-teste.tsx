import { useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { useTestarAtendimento, type TesteAgente, type VersaoDoTeste } from "../api/teste";

const LIMITE = 2000;

// códigos do veto (spec 018, cenário 19) na língua do escritório
const VETOS: Record<string, string> = {
  atendimento: "A conversa não estava mais no atendimento automático.",
  janela: "A janela de 24 horas do WhatsApp estava fechada.",
  promessa_juridica: "Prometia resultado, prazo de processo ou honorário fora da tabela.",
  termo_interno: "Usava termo interno do sistema com o cliente.",
  repeticao: "Repetia uma mensagem já enviada na conversa.",
  nega_automatico: "Dizia ser uma pessoa quando o cliente perguntou.",
};

const real = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "BRL",
  minimumFractionDigits: 2,
  maximumFractionDigits: 4,
});
const inteiro = new Intl.NumberFormat("pt-BR");

export function PainelDeTeste({ temRascunho }: { temRascunho: boolean }) {
  const testar = useTestarAtendimento();
  const [mensagem, setMensagem] = useState("");
  const [escolha, setEscolha] = useState<VersaoDoTeste>("rascunho");
  const versao: VersaoDoTeste = temRascunho ? escolha : "publicada";
  const valida = mensagem.trim().length > 0 && mensagem.length <= LIMITE;

  return (
    <section aria-labelledby="titulo-do-teste" className="space-y-4 border-t border-border pt-6">
      <div className="space-y-1">
        <h2 id="titulo-do-teste" className="font-medium">
          Testar antes de publicar
        </h2>
        <p className="text-sm text-muted-foreground">
          O teste roda o atendimento de verdade e é cobrado como uma conversa. Nada é enviado ao
          cliente e nenhuma conversa ou ficha muda.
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
            A resposta pode levar até um minuto.
          </p>
        )}
      </div>
      {erro !== null && !testando && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(erro)}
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
          {inteiro.format(valor.length)} / {inteiro.format(LIMITE)}
        </span>
      </div>
      <textarea
        id="mensagem-de-teste"
        maxLength={LIMITE}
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
        {inteiro.format(teste.tokensEntrada)} tokens de entrada ·{" "}
        {inteiro.format(teste.tokensSaida)} de saída · custo{" "}
        {real.format(teste.custoCentavos / 100)}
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

function mensagemDoErro(erro: Error): string {
  const status = erro instanceof ErroDaApi ? erro.status : 0;
  const titulo = erro instanceof ErroDaApi ? erro.titulo : undefined;
  if (status === 409 && titulo !== undefined && /rascunho/i.test(titulo)) {
    return "Não há mais rascunho para testar. Escolha a versão publicada ou salve as instruções.";
  }
  if (status === 409) return "A IA ainda não foi configurada no servidor.";
  if (status === 503) return "A IA não respondeu; tente de novo.";
  if (status === 429) return "Muitos testes em pouco tempo. Espere um minuto e tente de novo.";
  if (status === 400) return "A mensagem precisa ter de 1 a 2.000 caracteres.";
  if (status === 403) return "Só um admin testa o atendimento.";
  return "Não foi possível testar. Tente de novo.";
}
