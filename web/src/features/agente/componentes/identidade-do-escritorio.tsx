import { cn } from "cn";
import { useId, useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  IDENTIDADE_MAX,
  IDENTIDADE_MIN,
  useIdentidade,
  usePublicarIdentidade,
  useRestaurarIdentidade,
  type VersaoIdentidade,
} from "../api/identidade";
import { formatarDataHora, formatarNumero, mensagemDoErro } from "../formatacao";

// um texto só para todos os agentes do escritório, com versões (spec 062)
export function IdentidadeDoEscritorio({ admin }: { admin: boolean }) {
  const consulta = useIdentidade();
  // fica aqui: publicar troca a versão e remonta o editor, o aviso de publicado tem de sobreviver
  const publicar = usePublicarIdentidade();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo a identidade do escritório">
        <Esqueleto className="h-56 w-full" />
      </Carregando>
    );
  }
  if (consulta.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler a identidade do escritório."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const { publicada, versoes } = consulta.data;
  return (
    <div className="space-y-4">
      <AvisoDeFalha consulta={consulta} />
      <p className="text-sm text-muted-foreground">
        Este texto vale para todos os agentes do escritório: quem vocês são, como falam e o que
        nunca prometem.
        {!admin && " Só um admin muda a identidade."}
      </p>
      {admin ? (
        <Editor key={publicada?.versao ?? 0} inicial={publicada?.texto ?? ""} publicar={publicar} />
      ) : (
        <SoLeitura publicada={publicada} />
      )}
      {versoes.length > 0 && (
        <Historico versoes={versoes} publicada={publicada?.versao} admin={admin} />
      )}
    </div>
  );
}

function SoLeitura({ publicada }: { publicada: VersaoIdentidade | undefined }) {
  if (publicada === undefined) {
    return <EstadoVazio titulo="O escritório ainda não escreveu a identidade" />;
  }
  return <p className="rounded-lg bg-muted p-3 text-sm whitespace-pre-wrap">{publicada.texto}</p>;
}

interface PropsDoEditor {
  inicial: string;
  publicar: ReturnType<typeof usePublicarIdentidade>;
}

function Editor({ inicial, publicar }: PropsDoEditor) {
  const id = useId();
  const [texto, setTexto] = useState(inicial);
  const tamanho = texto.trim().length;
  const curto = tamanho < IDENTIDADE_MIN;
  const longo = texto.length > IDENTIDADE_MAX;
  const igual = texto === inicial;
  return (
    <div className="space-y-2">
      <label htmlFor={id} className="text-sm font-medium">
        Identidade do escritório
      </label>
      <textarea
        id={id}
        value={texto}
        aria-invalid={longo || (curto && texto.length > 0)}
        aria-describedby={`${id}-contador`}
        onChange={(evento) => setTexto(evento.target.value)}
        className="min-h-56 w-full resize-y rounded-lg border border-input bg-card p-3 text-sm leading-relaxed focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none aria-invalid:border-destructive"
      />
      <Contador id={`${id}-contador`} tamanho={texto.length} curto={curto} longo={longo} />
      <Button
        disabled={curto || longo || igual || publicar.isPending}
        onClick={() => publicar.mutate(texto)}
      >
        {publicar.isPending ? "Publicando…" : "Publicar"}
      </Button>
      {publicar.isSuccess && igual && (
        <p role="status" className="text-xs text-muted-foreground">
          Publicada. Vale a partir da próxima mensagem do cliente.
        </p>
      )}
      {publicar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(publicar.error, { padrao: "Não foi possível publicar. Tente de novo." })}
        </p>
      )}
    </div>
  );
}

interface PropsDoContador {
  id: string;
  tamanho: number;
  curto: boolean;
  longo: boolean;
}

function Contador({ id, tamanho, curto, longo }: PropsDoContador) {
  return (
    <p
      id={id}
      className={cn(
        "flex justify-between gap-2 text-xs tabular-nums",
        longo ? "text-destructive" : "text-muted-foreground",
      )}
    >
      <span>
        {curto && `Escreva pelo menos ${IDENTIDADE_MIN} caracteres.`}
        {longo && `Passou do limite de ${formatarNumero(IDENTIDADE_MAX)} caracteres.`}
      </span>
      <span>
        {formatarNumero(tamanho)} / {formatarNumero(IDENTIDADE_MAX)}
      </span>
    </p>
  );
}

interface PropsDoHistorico {
  versoes: VersaoIdentidade[];
  publicada: number | undefined;
  admin: boolean;
}

function Historico({ versoes, publicada, admin }: PropsDoHistorico) {
  const restaurar = useRestaurarIdentidade();
  return (
    <section className="space-y-2">
      <h2 className="text-sm font-medium">Versões</h2>
      <ol aria-label="Versões da identidade" className="divide-y border-y text-sm">
        {versoes.map((versao) => (
          <li key={versao.versao} className="flex flex-wrap items-baseline gap-x-3 gap-y-1 py-2">
            <span className="font-medium tabular-nums">Versão {versao.versao}</span>
            {versao.versao === publicada && (
              <span className="text-xs text-muted-foreground">Atende agora</span>
            )}
            <span className="flex-1 text-xs text-muted-foreground tabular-nums">
              {formatarDataHora(versao.criadoEm)}{" "}
              {versao.criadoPor === undefined ? "pelo sistema" : `por ${versao.criadoPor}`}
            </span>
            {admin && versao.versao !== publicada && (
              <Button
                variante="contorno"
                className="h-8"
                disabled={restaurar.isPending}
                onClick={() => restaurar.mutate(versao.versao)}
              >
                Restaurar versão {versao.versao}
              </Button>
            )}
          </li>
        ))}
      </ol>
      {restaurar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(restaurar.error, {
            padrao: "Não foi possível restaurar essa versão. Tente de novo.",
          })}
        </p>
      )}
    </section>
  );
}
