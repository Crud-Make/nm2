import { useState } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { useTestarAgente, type VersaoDoTeste } from "../api/teste";
import { formatarNumero, MENSAGEM_DE_TESTE_MAX, mensagemDoErro } from "../formatacao";
import { ResultadoDoTeste } from "./resultado-do-teste";

interface Props {
  // "atendimento" ou o id do agente criado
  papel: string;
  temRascunho: boolean;
}

export function PainelDeTeste({ papel, temRascunho }: Props) {
  const testar = useTestarAgente(papel);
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
      {testar.isSuccess && <ResultadoDoTeste teste={testar.data} />}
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

// o 409 traz no title o motivo (sem rascunho, atendimento sem configuração); 503 e 429 têm texto da tela
const ERROS_DO_TESTE = {
  padrao: "Não foi possível testar. Tente de novo.",
  porStatus: {
    400: `A mensagem precisa ter de 1 a ${formatarNumero(MENSAGEM_DE_TESTE_MAX)} caracteres.`,
    429: "Muitos testes em pouco tempo. Espere um minuto e tente de novo.",
    503: "O atendimento automático não respondeu; tente de novo em instantes.",
  },
};
