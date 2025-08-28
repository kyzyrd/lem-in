const canvas = document.getElementById('canvas');
const ctx = canvas.getContext('2d');

document.getElementById('runBtn').onclick = () => {
  const fileInput = document.getElementById('fileInput');
  const file = fileInput.files[0];
  const formData = new FormData();
  formData.append("file", file);

  fetch("/api/run", { method: "POST", body: formData })
    .then(res => res.json())
    .then(data => {
      drawGraph(data.rooms, data.links);
      animateAnts(data.rooms, data.ant_moves);
    });
};

function drawGraph(rooms, links) {
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  ctx.fillStyle = "black";
  links.forEach(link => {
    const a = rooms.find(r => r.Name === link[0]);
    const b = rooms.find(r => r.Name === link[1]);
    ctx.beginPath();
    ctx.moveTo(a.X*50+50, a.Y*50+50);
    ctx.lineTo(b.X*50+50, b.Y*50+50);
    ctx.stroke();
  });
  rooms.forEach(r => {
    ctx.beginPath();
    ctx.arc(r.X*50+50, r.Y*50+50, 10, 0, Math.PI*2);
    ctx.fill();
    ctx.fillText(r.Name, r.X*50+40, r.Y*50+40);
  });
}

function animateAnts(rooms, ant_moves) {
  let step = 0;
  const interval = setInterval(() => {
    if (step >= ant_moves.length) return clearInterval(interval);
    const moves = ant_moves[step].split(" ");
    ctx.clearRect(0,0,canvas.width,canvas.height);
    drawGraph(rooms, []); 
    moves.forEach(move => {
      const [id, roomName] = move.split("-");
      const r = rooms.find(r => r.Name === roomName);
      ctx.fillStyle = "red";
      ctx.beginPath();
      ctx.arc(r.X*50+50, r.Y*50+50, 6, 0, Math.PI*2);
      ctx.fill();
    });
    step++;
  }, 500);
}
