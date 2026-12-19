import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useColarTexto } from "../api/arquivos";
import {
  useBuscaNatJus,
  useBuscaPNCP,
  useEnviarPrint,
  useImagemDoPrint,
  type ContratoPNCP,
} from "../api/fontes-publicas";
import { detalheDoErro } from "../api/problema";
import { EscolherArquivo } from "./escolher-arquivo";

// spec 066-J: print do processo (a IA lê a imagem), NatJus e PNCP; o escolhido vira documento do processo

interface Props {
  contatoId: string;
  aoTerminar: () => void;
}

const LIMITE_PRINT = 5 * 1024 * 1024;

function avisoDaFonte(erro: unknown, padrao: string): string {
  if (ehStatus(erro, 503))
    return detalheDoErro(erro) ?? "A fonte está fora do ar. Siga sem ela ou tente de novo.";
  if (ehStatus(erro, 422)) return detalheDoErro(erro) ?? padrao;
  if (ehStatus(erro, 413)) return "A imagem passa de 5 MB.";
  if (ehStatus(erro, 429)) return "Muitos pedidos seguidos. Espere um minuto e tente de novo.";
  return "Não foi possível falar com o servidor. Confira a conexão e tente de novo.";
}

function Aviso({ texto }: { texto: string | null }) {
  if (texto === null) return null;
  return (
    <p role="alert" className="text-sm text-destructive">
      {texto}
    </p>
  );
}

// vários prints de uma vez; cada um vira um documento e a IA transcreve em segundo plano
export function EnviarPrints({ contatoId, aoTerminar }: Props) {
  const enviar = useEnviarPrint(contatoId);
  const [aviso, setAviso] = useState<string | null>(null);
  const escolher = async (arquivos: File[]) => {
    setAviso(null);
    for (const a of arquivos) {
      if (a.size > LIMITE_PRINT) {
        setAviso(`${a.name} passa de 5 MB.`);
        continue;
      }
      try {
        await enviar.mutateAsync(a);
      } catch (erro) {
        setAviso(`${a.name}: ${avisoDaFonte(erro, "não é PNG nem JPEG.")}`);
      }
    }
  };
  return (
    <div className="space-y-3 border-y py-3">
      <p className="text-sm text-muted-foreground">
        Prints de tela do processo (PNG ou JPEG, até 5 MB cada). A IA lê o texto da imagem.
      </p>
      <div className="flex flex-wrap gap-2">
        <EscolherArquivo
          rotulo={enviar.isPending ? "Enviando…" : "Escolher prints"}
          aceita="image/png,image/jpeg,.png,.jpg,.jpeg"
          ocupado={enviar.isPending}
          aoEscolherVarios={(arquivos) => void escolher(arquivos)}
        />
        <Button variante="fantasma" disabled={enviar.isPending} onClick={aoTerminar}>
          Fechar
        </Button>
      </div>
      <Aviso texto={aviso} />
    </div>
  );
}

export function MiniaturaDoPrint({ id, titulo }: { id: string; titulo: string }) {
  const imagem = useImagemDoPrint(id);
  if (imagem.data === undefined) return <div className="h-16 w-24 rounded bg-muted" />;
  return (
    <a href={imagem.data} target="_blank" rel="noreferrer" title="Abrir o print">
      <img src={imagem.data} alt={titulo} className="h-16 w-24 rounded border object-cover" />
    </a>
  );
}

export function BuscarNatJus({ contatoId, aoTerminar }: Props) {
  const buscar = useBuscaNatJus();
  const usar = useColarTexto(contatoId);
  const [q, setQ] = useState("");
  const [usados, setUsados] = useState<string[]>([]);
  const resumo = buscar.data?.resumo ?? "";
  return (
    <div className="space-y-3 border-y py-3">
      <form
        className="flex flex-wrap items-end gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          if (q.trim() !== "") buscar.mutate(q.trim());
        }}
      >
        <div className="min-w-64 flex-1 space-y-1">
          <Label htmlFor="natjus-q">Medicamento, procedimento ou tecnologia</Label>
          <Input id="natjus-q" maxLength={200} value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        <Button type="submit" disabled={buscar.isPending || q.trim() === ""}>
          {buscar.isPending ? "Buscando no e-NatJus…" : "Buscar notas técnicas"}
        </Button>
        <Button variante="fantasma" onClick={aoTerminar}>
          Fechar
        </Button>
      </form>
      <Aviso texto={buscar.isError ? avisoDaFonte(buscar.error, "Consulta inválida.") : null} />
      {buscar.data !== undefined && buscar.data.resultados.length === 0 && (
        <p className="text-sm text-muted-foreground">Nenhuma nota técnica achada para este tema.</p>
      )}
      <ul className="divide-y">
        {buscar.data?.resultados.map((r) => (
          <li key={r.url} className="flex flex-wrap items-start justify-between gap-2 py-2">
            <div className="min-w-0 flex-1">
              <a
                href={r.url}
                target="_blank"
                rel="noreferrer"
                className="text-sm font-medium underline"
              >
                {r.titulo || r.url}
              </a>
              <p className="text-sm text-muted-foreground">{r.trecho}</p>
            </div>
            <Button
              variante="contorno"
              disabled={usar.isPending || usados.includes(r.url)}
              onClick={() =>
                usar.mutate(
                  {
                    titulo: (r.titulo || "Nota técnica NatJus").slice(0, 160),
                    texto: `${r.titulo}\n${r.trecho}\n\nResumo da busca no e-NatJus:\n${resumo}\n\nFonte: ${r.url}`,
                    chaveIdempotencia: crypto.randomUUID(),
                    origem: "natjus",
                    url: r.url,
                  },
                  { onSuccess: () => setUsados((u) => [...u, r.url]) },
                )
              }
            >
              {usados.includes(r.url) ? "Na minuta" : "Usar como fonte"}
            </Button>
          </li>
        ))}
      </ul>
      <Aviso
        texto={usar.isError ? avisoDaFonte(usar.error, "Não foi possível guardar a fonte.") : null}
      />
    </div>
  );
}

const reais = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });

export function BuscarPNCP({ contatoId, aoTerminar }: Props) {
  const buscar = useBuscaPNCP();
  const usar = useColarTexto(contatoId);
  const [cnpj, setCnpj] = useState("");
  const [objeto, setObjeto] = useState("");
  const [usados, setUsados] = useState<string[]>([]);
  const guardar = (c: ContratoPNCP) =>
    usar.mutate(
      {
        titulo: `PNCP ${c.numeroControle}`.slice(0, 160),
        texto: c.texto,
        chaveIdempotencia: crypto.randomUUID(),
        origem: "pncp",
        url: c.url,
      },
      { onSuccess: () => setUsados((u) => [...u, c.url]) },
    );
  return (
    <div className="space-y-3 border-y py-3">
      <form
        className="flex flex-wrap items-end gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          buscar.mutate(objeto.trim() === "" ? { cnpj } : { cnpj, objeto: objeto.trim() });
        }}
      >
        <div className="space-y-1">
          <Label htmlFor="pncp-cnpj">CNPJ do órgão</Label>
          <Input
            id="pncp-cnpj"
            maxLength={18}
            value={cnpj}
            onChange={(e) => setCnpj(e.target.value)}
          />
        </div>
        <div className="min-w-48 flex-1 space-y-1">
          <Label htmlFor="pncp-objeto">Objeto (opcional)</Label>
          <Input
            id="pncp-objeto"
            maxLength={200}
            value={objeto}
            onChange={(e) => setObjeto(e.target.value)}
          />
        </div>
        <Button type="submit" disabled={buscar.isPending || cnpj.replace(/\D/g, "").length !== 14}>
          {buscar.isPending ? "Buscando no PNCP…" : "Buscar contratos"}
        </Button>
        <Button variante="fantasma" onClick={aoTerminar}>
          Fechar
        </Button>
      </form>
      <p className="text-sm text-muted-foreground">Contratos publicados no último ano, até 50.</p>
      <Aviso texto={buscar.isError ? avisoDaFonte(buscar.error, "Confira o CNPJ.") : null} />
      {buscar.data?.length === 0 && (
        <p className="text-sm text-muted-foreground">Nenhum contrato achado.</p>
      )}
      <ul className="divide-y">
        {buscar.data?.map((c) => (
          <li key={c.url} className="flex flex-wrap items-start justify-between gap-2 py-2">
            <div className="min-w-0 flex-1 text-sm">
              <a href={c.url} target="_blank" rel="noreferrer" className="font-medium underline">
                {c.objeto}
              </a>
              <p className="text-muted-foreground tabular-nums">
                {c.fornecedor} · {reais.format(c.valorGlobal)} · assinado em {c.dataAssinatura}
              </p>
            </div>
            <Button
              variante="contorno"
              disabled={usar.isPending || usados.includes(c.url)}
              onClick={() => guardar(c)}
            >
              {usados.includes(c.url) ? "Na minuta" : "Usar como fonte"}
            </Button>
          </li>
        ))}
      </ul>
      <Aviso
        texto={usar.isError ? avisoDaFonte(usar.error, "Não foi possível guardar a fonte.") : null}
      />
    </div>
  );
}
