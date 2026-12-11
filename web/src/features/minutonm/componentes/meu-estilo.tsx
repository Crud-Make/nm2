import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useEnviarPeca,
  useEstilo,
  useTirarPeca,
  type Estilo,
} from "../api/estilo";
import { ESTADOS_DO_DOCUMENTO, formatarDataHora } from "../formatacao";
import { EscolherArquivo } from "./escolher-arquivo";

const LIMITE_PECA = 20 * 1024 * 1024;
type Peca = Estilo["pecas"][number];

// peças antigas do próprio advogado: com 3 prontas, a minuta segue o jeito dele de escrever
export function MeuEstilo() {
  const consulta = useEstilo();
  return (
    <section aria-labelledby="titulo-estilo" className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="titulo-estilo" className="text-base font-semibold">
          Meu estilo
        </h2>
        <EnviarPeca />
      </div>
      <p className="border-l-2 border-atencao pl-3 text-sm text-texto-2">
        A IA recebe o texto das peças enviadas. Nomes de outras pessoas (partes,
        testemunhas) não são tarjados: prefira peças sem dados de clientes ou
        com eles já tirados.
      </p>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo o seu estilo">
          <Esqueleto className="h-16 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler o seu estilo."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <Pecas estilo={consulta.data} />
      )}
    </section>
  );
}

function Pecas({ estilo }: { estilo: Estilo }) {
  const prontas = estilo.pecas.filter((p) => p.estado === "pronto").length;
  return (
    <>
      <p className={cn("text-sm", !estilo.ativo && "font-medium text-atencao")}>
        {prontas} de {estilo.minimo} peças prontas.{" "}
        {estilo.ativo
          ? "As suas minutas seguem o seu estilo."
          : `Até lá, as minutas saem em estilo neutro. Envie ${estilo.minimo} peças suas (.docx ou PDF).`}
      </p>
      {estilo.pecas.length === 0 ? (
        <EstadoVazio titulo="Nenhuma peça sua enviada">
          Petições ou recursos que você já escreveu ensinam o vocabulário e a
          forma.
        </EstadoVazio>
      ) : (
        <ul className="divide-y border-y">
          {estilo.pecas.map((p) => (
            <LinhaDaPeca key={p.id} peca={p} />
          ))}
        </ul>
      )}
    </>
  );
}

export function EnviarPeca() {
  const enviar = useEnviarPeca();
  const [grande, setGrande] = useState(false);
  return (
    <div className="space-y-1 text-right">
      <EscolherArquivo
        rotulo="Enviar peça"
        aceita=".docx,.pdf,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
        ocupado={enviar.isPending}
        aoEscolher={(arquivo) => {
          setGrande(arquivo.size > LIMITE_PECA);
          if (arquivo.size <= LIMITE_PECA) enviar.mutate(arquivo);
        }}
      />
      {grande && (
        <p className="text-sm text-destructive">O arquivo passa de 20 MB.</p>
      )}
      {enviar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível enviar. Confira se é .docx ou PDF e tente de novo.
        </p>
      )}
    </div>
  );
}

function LinhaDaPeca({ peca }: { peca: Peca }) {
  const tirar = useTirarPeca();
  const problema =
    peca.estado === "ilegivel" || peca.estado === "grande_demais";
  return (
    <li className="flex flex-wrap items-center gap-x-6 gap-y-1 py-2">
      <p className="min-w-0 flex-1 truncate text-sm font-medium">
        {peca.nomeArquivo}
      </p>
      <p className="text-sm text-muted-foreground tabular-nums">
        {formatarDataHora(peca.criadoEm)}
      </p>
      <p className={cn("text-sm", problema && "font-medium text-destructive")}>
        {ESTADOS_DO_DOCUMENTO[peca.estado]}
      </p>
      <Button
        variante="fantasma"
        className="h-8"
        aria-label={`Tirar ${peca.nomeArquivo} do estilo`}
        disabled={tirar.isPending}
        onClick={() => tirar.mutate(peca.id)}
      >
        Tirar
      </Button>
      {problema && peca.motivo !== undefined && (
        <p className="w-full text-sm text-destructive">{peca.motivo}</p>
      )}
      {tirar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          Não foi possível tirar a peça. Tente de novo.
        </p>
      )}
    </li>
  );
}
