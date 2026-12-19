import { useState } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { eventosDoPeriodo, type Tarefa, useColaboradores } from "../../api/evento";
import { TIPOS } from "./campos-do-evento";
import { Janela } from "./janela";

type Periodo = "semana" | "mes";
const SELECT = "h-9 w-full rounded-md border border-input bg-card px-2 text-sm";
const dataHora = new Intl.DateTimeFormat("pt-BR", {
  dateStyle: "short",
  timeStyle: "short",
  timeZone: "America/Sao_Paulo",
});

function intervalo(base: Date, periodo: Periodo): [Date, Date] {
  if (periodo === "mes") {
    return [
      new Date(base.getFullYear(), base.getMonth(), 1),
      new Date(base.getFullYear(), base.getMonth() + 1, 1),
    ];
  }
  const de = new Date(base.getFullYear(), base.getMonth(), base.getDate() - base.getDay());
  return [de, new Date(de.getFullYear(), de.getMonth(), de.getDate() + 7)];
}

const nomeDoArquivo = (s: string) =>
  s
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-");

async function gerarPdf(titulo: string, eventos: Tarefa[], arquivo: string) {
  const [{ jsPDF }, { autoTable }] = await Promise.all([
    import("jspdf"),
    import("jspdf-autotable"),
  ]);
  const doc = new jsPDF();
  doc.text(titulo, 14, 16);
  autoTable(doc, {
    startY: 22,
    head: [["Quando", "Tipo", "Título", "Responsável", "Duração"]],
    body: eventos
      .sort((a, b) => (a.inicio ?? "").localeCompare(b.inicio ?? ""))
      .map((e) => [
        dataHora.format(new Date(e.inicio ?? "")),
        TIPOS.find((t) => t.valor === e.tipo)?.rotulo ?? "Tarefa",
        e.descricao,
        e.responsavel?.nome ?? "—",
        `${e.duracaoMin ?? 0} min`,
      ]),
  });
  doc.save(arquivo);
}

export function BaixarAgenda({ dataDaTela }: { dataDaTela: Date }) {
  const [aberto, setAberto] = useState(false);
  const [periodo, setPeriodo] = useState<Periodo>("semana");
  const [quem, setQuem] = useState("");
  const [estado, setEstado] = useState<"parado" | "gerando" | "erro">("parado");
  const equipe = useColaboradores();
  const baixar = async () => {
    setEstado("gerando");
    try {
      const [de, ate] = intervalo(dataDaTela, periodo);
      const nome = equipe.data?.find((u) => u.id === quem)?.nome ?? "todos";
      const rotulo =
        periodo === "mes"
          ? `${de.getMonth() + 1}-${de.getFullYear()}`
          : `semana-${de.toISOString().slice(0, 10)}`;
      await gerarPdf(
        `Agenda ${rotulo} (${nome})`,
        await eventosDoPeriodo(de, ate, quem || undefined),
        `agenda-${rotulo}-${nomeDoArquivo(nome)}.pdf`,
      );
      setEstado("parado");
      setAberto(false);
    } catch {
      setEstado("erro");
    }
  };
  return (
    <>
      <Button variante="contorno" onClick={() => setAberto(true)}>
        Baixar agenda
      </Button>
      {aberto && (
        <Janela titulo="Baixar agenda" aoFechar={() => setAberto(false)}>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="pdf-periodo">Período</Label>
            <select
              id="pdf-periodo"
              className={SELECT}
              value={periodo}
              onChange={(e) => setPeriodo(e.target.value === "mes" ? "mes" : "semana")}
            >
              <option value="semana">Semana</option>
              <option value="mes">Mês</option>
            </select>
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="pdf-quem">Colaborador</Label>
            <select
              id="pdf-quem"
              className={SELECT}
              value={quem}
              onChange={(e) => setQuem(e.target.value)}
            >
              <option value="">Todos</option>
              {equipe.data?.map((u) => (
                <option key={u.id} value={u.id}>
                  {u.nome}
                </option>
              ))}
            </select>
          </div>
          {estado === "erro" && (
            <p role="alert" className="text-sm text-destructive">
              Não foi possível gerar o PDF. Tente de novo.
            </p>
          )}
          <Button disabled={estado === "gerando"} onClick={() => void baixar()}>
            {estado === "gerando" ? "Gerando…" : "Baixar PDF"}
          </Button>
        </Janela>
      )}
    </>
  );
}
