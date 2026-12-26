import { useState } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import {
  emAndamento,
  usePedirPesquisa,
  usePesquisas,
  useRevisarRelatorio,
  type PesquisaProfunda,
} from "../api/pesquisas";
import { FontesDaWeb } from "../editor/componentes/fontes-da-web";

const AREA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

interface Props {
  sigilosa: boolean;
  // "" = nenhuma pesquisa anexada
  anexada: string;
  aoAnexar: (pesquisaId: string) => void;
}

const ROTULO_DO_ESTADO: Record<PesquisaProfunda["estado"], string> = {
  planejando: "Montando o plano",
  pesquisando: "Pesquisando",
  escrevendo: "Escrevendo o relatório",
  concluida: "Concluída",
  falhou: "Falhou",
};

// pede a pesquisa; a chave vale para um pedido (repetir após erro reusa)
function usePedido(sigilosa: boolean, aoPedir: (id: string) => void) {
  const pedir = usePedirPesquisa();
  const [pergunta, setPergunta] = useState("");
  const [chave, setChave] = useState(() => crypto.randomUUID());
  const enviar = () =>
    pedir.mutate(
      { pergunta: pergunta.trim(), sigilosa, chaveIdempotencia: chave },
      {
        onSuccess: (p) => {
          aoPedir(p.id);
          setPergunta("");
          setChave(crypto.randomUUID());
        },
      },
    );
  return { pedir, pergunta, setPergunta, enviar };
}

// pesquisa profunda (spec 066-E): a IA planeja, busca na legislação, na base do escritório e na web, e escreve o
// relatório com fontes; o advogado revisa e anexa à minuta
export function PesquisaProfundaDoPedido({ sigilosa, anexada, aoAnexar }: Props) {
  const pesquisas = usePesquisas();
  const [abertaId, setAbertaId] = useState("");
  const aberta = pesquisas.data?.find((p) => p.id === abertaId);
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium">Pesquisa profunda</legend>
      <p className="text-sm text-muted-foreground">
        A IA monta um plano, pesquisa na legislação, na base do escritório
        {sigilosa ? " (sem web: segredo de justiça)" : " e na web"} e escreve um relatório com as
        fontes. Revise e anexe à minuta.
      </p>
      <NovaPesquisa sigilosa={sigilosa} aoPedir={setAbertaId} />
      <Anteriores
        pesquisas={pesquisas.data ?? []}
        abertaId={abertaId}
        aoAbrir={setAbertaId}
        anexada={anexada}
      />
      {aberta !== undefined && (
        <Relatorio
          key={`${aberta.id}:${aberta.estado}`}
          pesquisa={aberta}
          anexada={anexada === aberta.id}
          aoAnexar={aoAnexar}
        />
      )}
    </fieldset>
  );
}

function NovaPesquisa({ sigilosa, aoPedir }: { sigilosa: boolean; aoPedir: (id: string) => void }) {
  const { pedir, pergunta, setPergunta, enviar } = usePedido(sigilosa, aoPedir);
  return (
    <>
      <Label htmlFor="pergunta-da-pesquisa">O que pesquisar</Label>
      <textarea
        id="pergunta-da-pesquisa"
        rows={3}
        maxLength={2000}
        className={AREA}
        placeholder="Ex.: prazo prescricional da ação de cobrança de seguro de vida"
        value={pergunta}
        onChange={(e) => setPergunta(e.target.value)}
      />
      <Button
        variante="contorno"
        disabled={pergunta.trim().length < 3 || pedir.isPending}
        onClick={enviar}
      >
        {pedir.isPending ? "Pedindo…" : "Pesquisar"}
      </Button>
      {pedir.isError && (
        <p className="text-sm text-destructive">Não foi possível pedir a pesquisa.</p>
      )}
    </>
  );
}

interface PropsAnteriores {
  pesquisas: PesquisaProfunda[];
  abertaId: string;
  aoAbrir: (id: string) => void;
  anexada: string;
}

function Anteriores({ pesquisas, abertaId, aoAbrir, anexada }: PropsAnteriores) {
  if (pesquisas.length === 0) return null;
  return (
    <ul className="space-y-1 text-sm">
      {pesquisas.slice(0, 5).map((p) => (
        <li key={p.id}>
          <button
            type="button"
            className={p.id === abertaId ? "font-medium underline" : "hover:underline"}
            onClick={() => aoAbrir(p.id)}
          >
            {p.pergunta.slice(0, 90)}
          </button>
          <span className="text-muted-foreground">
            {" "}
            · {ROTULO_DO_ESTADO[p.estado]}
            {emAndamento(p) && p.plano.length > 0 && ` (${p.passosFeitos} de ${p.plano.length})`}
            {p.id === anexada && " · anexada"}
          </span>
        </li>
      ))}
    </ul>
  );
}

interface PropsRelatorio {
  pesquisa: PesquisaProfunda;
  anexada: boolean;
  aoAnexar: (pesquisaId: string) => void;
}

function Progresso({ pesquisa }: { pesquisa: PesquisaProfunda }) {
  return (
    <div className="space-y-1 text-sm" aria-live="polite">
      <p>
        {ROTULO_DO_ESTADO[pesquisa.estado]}
        {pesquisa.plano.length > 0 &&
          `: passo ${pesquisa.passosFeitos} de ${pesquisa.plano.length}`}
      </p>
      <ol className="list-decimal pl-5 text-muted-foreground">
        {pesquisa.plano.map((q, i) => (
          <li key={q} className={i < pesquisa.passosFeitos ? "line-through" : ""}>
            {q}
          </li>
        ))}
      </ol>
    </div>
  );
}

function Relatorio({ pesquisa, anexada, aoAnexar }: PropsRelatorio) {
  if (pesquisa.estado === "falhou") {
    return (
      <p className="text-sm text-destructive">{pesquisa.motivoFalha ?? "A pesquisa falhou."}</p>
    );
  }
  if (emAndamento(pesquisa)) return <Progresso pesquisa={pesquisa} />;
  return <Revisao pesquisa={pesquisa} anexada={anexada} aoAnexar={aoAnexar} />;
}

// o endereço no textarea é só texto; aqui a página abre, com o número que o relatório cita
const paginasDaWeb = (fontes: PesquisaProfunda["fontes"]) =>
  fontes.flatMap((f) =>
    f.url ? [{ url: f.url, titulo: `[${f.numero}] ${f.titulo || f.url}`, trecho: f.trecho }] : [],
  );

// o relatório concluído: o advogado edita, salva e anexa (anexar pede a revisão salva)
function Revisao({ pesquisa, anexada, aoAnexar }: PropsRelatorio) {
  const revisar = useRevisarRelatorio();
  const [texto, setTexto] = useState(pesquisa.relatorio);
  const mudou = texto !== pesquisa.relatorio;
  return (
    <div className="space-y-2">
      {pesquisa.webIndisponivel && (
        <p className="text-sm text-muted-foreground">
          A busca na web não rodou; o relatório saiu sem ela.
        </p>
      )}
      <Label htmlFor="relatorio-da-pesquisa">Relatório ({pesquisa.fontes.length} fontes)</Label>
      <textarea
        id="relatorio-da-pesquisa"
        rows={14}
        maxLength={60000}
        className={AREA}
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      <FontesDaWeb fontes={paginasDaWeb(pesquisa.fontes)} />
      <div className="flex flex-wrap gap-2">
        <Button
          variante="contorno"
          disabled={!mudou || texto.trim() === "" || revisar.isPending}
          onClick={() => revisar.mutate({ id: pesquisa.id, relatorio: texto })}
        >
          {revisar.isPending ? "Salvando…" : "Salvar revisão"}
        </Button>
        <Button disabled={mudou} onClick={() => aoAnexar(anexada ? "" : pesquisa.id)}>
          {anexada ? "Tirar da minuta" : "Anexar à minuta"}
        </Button>
      </div>
      {mudou && <p className="text-xs text-muted-foreground">Salve a revisão antes de anexar.</p>}
      {revisar.isError && <p className="text-sm text-destructive">Não foi possível salvar.</p>}
    </div>
  );
}
