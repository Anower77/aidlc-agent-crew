import type { MessagePart } from "@/lib/api/types";

export function MessagePartView({ part }: { part: MessagePart }) {
  if (part.type === "text") {
    return (
      <p className="max-w-[88%] rounded-2xl rounded-bl-md bg-white px-3 py-2.5 whitespace-pre-wrap">{part.text}</p>
    );
  }

  if (part.type === "lines") {
    return (
      <div className="max-w-[92%] rounded-2xl rounded-bl-md bg-white px-3 py-2.5">
        {part.title ? <p className="font-bold">{part.title}</p> : null}
        <ul className={part.title ? "mt-2 space-y-1.5" : "space-y-1.5"}>
          {part.rows.map((row, index) => (
            <li key={`${row.label}-${index}`} className="flex justify-between gap-3">
              <span>
                {row.label}
                {row.detail ? <span className="text-[#5E6B62]"> {row.detail}</span> : null}
              </span>
              <b>{row.value}</b>
            </li>
          ))}
        </ul>
      </div>
    );
  }

  return (
    <div className="max-w-[92%] overflow-x-auto rounded-2xl rounded-bl-md bg-white px-3 py-2.5">
      <table className="w-full border-collapse text-left">
        <thead>
          <tr>
            {part.columns.map((column, index) => (
              <th key={`${column}-${index}`} className="pr-3 pb-1 font-bold">
                {column}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {part.rows.map((row, rowIndex) => (
            <tr key={rowIndex}>
              {row.map((cell, cellIndex) => (
                <td key={cellIndex} className="pr-3 align-top">
                  {cell}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
