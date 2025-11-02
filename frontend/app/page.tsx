type Item = {
  name: string;
};

const items: Item[] = [
  {
    name: 'Test',
  },
];

export default function Home() {
  return (
    <div>
      <table>
        <thead>
          <tr>
            <th>Name</th>
          </tr>
        </thead>
        <tbody>
          {items.map(item => (
            <tr key={item.name}>
              <td>{ item.name }</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
