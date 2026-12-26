import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro } from "@/ui/estado";

import { ErroDaIa } from "../api/ia";
import { useLerProtocolo, type ProtocoloLido } from "../api/protocolo";
import { lerAnexo } from "../pdf";
import { RevisarProtocolo } from "./revisar-protocolo";

interface Props {
  aoGravar: (id: string, jaExistia: boolean) => void;
  aoCancelar: () => void;
}

type Arquivo = { nome: string; texto: string };

function useProtocolo() {
  const ler = useLerProtocolo();
  const [arquivo, setArquivo] = useState<Arquivo>();
  const [erroDoPdf, setErroDoPdf] = useState<string>();
  const [lido, setLido] = useState<ProtocoloLido>();
  const recomecar = () => {
    ler.reset();
    setArquivo(undefined);
    setErroDoPdf(undefined);
    setLido(undefined);
  };
  const analisar = (a: Arquivo) =>
    ler.mutate({ texto: a.texto, nomeArquivo: a.nome }, { onSuccess: setLido });
  async function escolher(f: File) {
    setErroDoPdf(undefined);
    const leitura = await lerAnexo(f);
    if (!leitura.ok) return setErroDoPdf(leitura.motivo);
    setArquivo(leitura);
    analisar(leitura);
  }
  return { ler, arquivo, erroDoPdf, lido, recomecar, analisar, escolher };
}

// spec 055-B, igual ao ProtocoloInteligenteModal do NM ONE: enviar, lendo, erro e revisar; só grava na confirmação
export function ProtocoloInteligente({ aoGravar, aoCancelar }: Props) {
  const s = useProtocolo();
  return (
    <section aria-label="Protocolo inteligente" className="h-full space-y-3 overflow-y-auto p-4">
      <h2 className="text-base font-semibold">Protocolo inteligente</h2>
      {s.lido !== undefined ? (
        <RevisarProtocolo
          lido={s.lido}
          aoGravar={aoGravar}
          aoOutro={s.recomecar}
          aoCancelar={aoCancelar}
        />
      ) : s.ler.isPending ? (
        <Carregando rotulo="Lendo o comprovante">
          <p className="text-sm">Lendo {s.arquivo?.nome}…</p>
          <p className="text-xs text-muted-foreground">
            Extraindo o texto e identificando os dados do processo
          </p>
        </Carregando>
      ) : s.erroDoPdf !== undefined || s.ler.isError ? (
        <Erro s={s} aoCancelar={aoCancelar} />
      ) : (
        <Enviar aoEscolher={(f) => void s.escolher(f)} aoCancelar={aoCancelar} />
      )}
    </section>
  );
}

// erro da IA tenta de novo com o mesmo texto; PDF sem texto pede outro arquivo
function Erro({ s, aoCancelar }: { s: ReturnType<typeof useProtocolo>; aoCancelar: () => void }) {
  const arquivo = s.erroDoPdf === undefined ? s.arquivo : undefined;
  const mensagem =
    s.erroDoPdf ??
    (s.ler.error instanceof ErroDaIa ? s.ler.error.message : "Não foi possível falar com a IA.");
  return (
    <div className="space-y-3">
      <EstadoErro
        mensagem={mensagem}
        aoTentar={arquivo !== undefined ? () => s.analisar(arquivo) : s.recomecar}
        rotuloDaAcao={arquivo !== undefined ? "Tentar de novo" : "Escolher outro arquivo"}
      />
      <Button variante="fantasma" onClick={aoCancelar}>
        Fechar
      </Button>
    </div>
  );
}

function Enviar(p: { aoEscolher: (f: File) => void; aoCancelar: () => void }) {
  return (
    <div className="max-w-2xl space-y-3">
      <p className="text-sm text-muted-foreground">
        Protocole normalmente no sistema oficial e envie aqui o comprovante em PDF. A IA lê o
        documento e preenche os campos — você confere tudo antes de gravar.
      </p>
      <label className="block cursor-pointer rounded-md border border-dashed px-4 py-6 text-center hover:bg-muted/40">
        <input
          type="file"
          accept="application/pdf"
          className="sr-only"
          aria-label="Escolher o comprovante em PDF"
          onChange={(e) => {
            const f = e.target.files?.[0];
            if (f !== undefined) p.aoEscolher(f);
          }}
        />
        <span className="block text-sm font-medium">Escolher o comprovante em PDF</span>
        <span className="mt-1 block text-xs text-muted-foreground">
          O arquivo não sai do seu computador — só o texto é analisado
        </span>
      </label>
      <p className="text-xs text-muted-foreground">
        Documento escaneado (foto ou imagem) ainda não é lido automaticamente — nesse caso, use
        "Cadastrar processo" e preencha à mão.
      </p>
      <Button variante="fantasma" onClick={p.aoCancelar}>
        Cancelar
      </Button>
    </div>
  );
}
