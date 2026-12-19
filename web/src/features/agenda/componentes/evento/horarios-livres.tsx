import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useHorariosLivres } from "../../api/evento";

const formato = new Intl.DateTimeFormat("pt-BR", {
  weekday: "long",
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});

export function HorariosLivres() {
  const [aberto, setAberto] = useState(false);
  const [copiado, setCopiado] = useState(false);
  const consulta = useHorariosLivres(aberto);
  const texto = (consulta.data ?? []).map((h) => `- ${formato.format(new Date(h.inicio))}`);
  const copiar = async () => {
    await navigator.clipboard.writeText(`Tenho estes horários livres:\n${texto.join("\n")}`);
    setCopiado(true);
  };
  return (
    <div className="relative">
      <Button
        variante="contorno"
        aria-expanded={aberto}
        onClick={() => {
          setAberto(!aberto);
          setCopiado(false);
        }}
      >
        Horários livres
      </Button>
      {aberto && (
        <div className="absolute right-0 z-40 mt-2 w-72 space-y-3 rounded-2xl border bg-card p-4 text-sm shadow-lg">
          {consulta.isPending && (
            <Carregando rotulo="Buscando horários livres">
              <Esqueleto className="h-16 w-full" />
            </Carregando>
          )}
          {consulta.isError && ehStatus(consulta.error, 409) && (
            <p>
              Conecte a agenda do Google em{" "}
              <a href="/conexoes" className="underline">
                Conexões
              </a>
              .
            </p>
          )}
          {consulta.isError && !ehStatus(consulta.error, 409) && (
            <EstadoErro
              mensagem="Não foi possível ler os horários."
              aoTentar={() => void consulta.refetch()}
            />
          )}
          {consulta.isSuccess && texto.length === 0 && (
            <p>Nenhum horário livre nos próximos dias.</p>
          )}
          {consulta.isSuccess && texto.length > 0 && (
            <>
              <ul className="space-y-1 tabular-nums">
                {texto.map((t) => (
                  <li key={t}>{t.slice(2)}</li>
                ))}
              </ul>
              <Button onClick={() => void copiar()}>{copiado ? "Copiado" : "Copiar"}</Button>
            </>
          )}
        </div>
      )}
    </div>
  );
}
