// ========================================
// Game State and DOM Elements
// ========================================
const maze = document.getElementById("maze");

let score = 0;
const scoreDisplay = document.getElementById("score");

let lives = 3;
const livesDisplay = document.getElementById("lives");

const timerDisplay = document.getElementById("timer");
let elapsedTime = 0;
let gameStarted = false;

const pauseBtn = document.getElementById("pauseBtn");
const pauseScreen = document.getElementById("pauseScreen");
const continueBtn = document.getElementById("continueBtn");
const restartBtn = document.getElementById("restartBtn");
const pauseTitle = document.getElementById("pauseTitle");
let isPaused = false;

// ========================================
// Pause, Continue, and Restart Controls
// ========================================
pauseBtn.addEventListener("click", function () {
    isPaused = !isPaused;

    pauseScreen.style.display = isPaused ? "flex" : "none";
});

continueBtn.addEventListener("click", function () {
    isPaused = false;
    pauseScreen.style.display = "none";
});

//Restart the counters
restartBtn.addEventListener("click", function () {
    // Reset the Pac-Man
    maze.innerHTML = "";
    createMaze();
    pauseTitle.textContent = "PAUSED";
    continueBtn.style.display = "block";
    // Reset Pac-Man's position
    pacmanX = 18;
    pacmanY = 18;
    pacman.style.transform = `translate(${pacmanX}px, ${pacmanY}px)`;

    ghostX = 240;
    ghostY = 250;
    ghost.style.transform = `translate(${ghostX}px, ${ghostY}px)`;

    ghostPath = [];
    ghostPathIndex = 0;

    // Reset score
    score = 0;
    scoreDisplay.textContent = score;

    // Reset lives
    lives = 3;
    livesDisplay.textContent = lives;

    // Reset timer
    elapsedTime = 0;
    timerDisplay.textContent = elapsedTime;
    gameStarted = false;

    // Reset movement and pause
    direction = "";
    lastTime = 0;
    isPaused = false;
    pauseScreen.style.display = "none";
});

// ========================================
// Maze Configuration
// ========================================
const ROWS = 31;
const COLS = 28;
const CELL_SIZE = 18;

const mazeLayout = [
    "############################",
    "#............##............#",
    "#.####.#####.##.#####.####.#",
    "#.#  #.#   #.##.#   #.#  #.#",
    "#.####.#####.##.#####.####.#",
    "#..........................#",
    "#.####.##.########.##.####.#",
    "#.####.##.########.##.####.#",
    "#......##....##....##......#",
    "######.#####.##.#####.######",
    "     #.#####.##.#####.#     ",
    "     #.##..........##.#     ",
    "     #.##.###  ###.##.#     ",
    "######.##.#      #.##.######",
    "..........#      #..........",
    "######.##.#      #.##.######",
    "     #.##.########.##.#     ",
    "     #.##..........##.#     ",
    "     #.##.########.##.#     ",
    "######.##.########.##.######",
    "#............##............#",
    "#.####.#####.##.#####.####.#",
    "#.####.#####.##.#####.####.#",
    "#...##................##...#",
    "###.##.##.########.##.##.###",
    "###.##.##.########.##.##.###",
    "#......##....##....##......#",
    "#.##########.##.##########.#",
    "#.##########.##.##########.#",
    "#..........................#",
    "############################"
];

// Create the maze by converting mazeLayout into HTML cells.
function createMaze() {
    for (let row = 0; row < mazeLayout.length; row++) {
        for (let col = 0; col < mazeLayout[row].length; col++) {

            const cell = document.createElement("div");

            if (mazeLayout[row][col] === "#") {
                cell.classList.add("cell", "wall");
            } else if (mazeLayout[row][col] === ".") {
                cell.classList.add("cell", "pellet");
            } else {
                cell.classList.add("cell");
            }

            maze.appendChild(cell);
        }
    }
}

createMaze();
// ========================================
// Player and Ghost Positions
// ========================================
let pacmanX = 18;
let pacmanY = 18;
let ghostX = 240;
let ghostY = 250;
let ghostPath = [];
let ghostPathIndex = 0;

const pacman = document.getElementById("pacman");
const ghost = document.getElementById("ghost");

// Store the direction when a key is pressed.
document.addEventListener("keydown", function (event) {

    if (event.key === "ArrowRight") {
        direction = "right";
    }

    if (event.key === "ArrowLeft") {
        direction = "left";
    }

    if (event.key === "ArrowUp") {
        direction = "up";
    }

    if (event.key === "ArrowDown") {
        direction = "down";
    }
});

// Stop movement when the key is released.
document.addEventListener("keyup", function (event) {
    if (event.key.startsWith("Arrow")) {
        direction = "";
    }
});

let direction = "";
let lastTime = 0;
const speed = 120; // pixels per second

// ========================================
// Game Loop and Pac-Man Movement
// ========================================
function gameLoop(timestamp) {

    if (lastTime === 0) {
        lastTime = timestamp;
    }

    if (isPaused) {
        requestAnimationFrame(gameLoop);
        return;
    }
    const deltaTime = (timestamp - lastTime) / 1000;
    lastTime = timestamp;

    if (gameStarted) {
        elapsedTime += deltaTime;
        timerDisplay.textContent = Math.floor(elapsedTime);
    }
    const distance = speed * deltaTime;

    moveGhost(deltaTime);
    checkGhostCollision();

    let newX = pacmanX;
    let newY = pacmanY;
    // Keep Pac-Man aligned with the maze corridors.
    if (direction === "right" || direction === "left") {
        newY = Math.round((pacmanY - 1) / CELL_SIZE) * CELL_SIZE + 1;
    }

    if (direction === "up" || direction === "down") {
        newX = Math.round((pacmanX - 1) / CELL_SIZE) * CELL_SIZE + 1;
    }

    if (direction === "right") {
        newX += distance;
    }

    if (direction === "left") {
        newX -= distance;
    }

    if (direction === "down") {
        newY += distance;
    }

    if (direction === "up") {
        newY -= distance;
    }
    // Tunnel on row 14
    if (Math.floor(pacmanY / CELL_SIZE) === 14) {
        // Exit right, reappear on the left
        if (newX + 16 > COLS * CELL_SIZE) {
            newX = 0;
        }

        // Exit left, reappear on the right
        if (newX < 0) {
            newX = COLS * CELL_SIZE - 16;
        }
    }

    if (canMove(newX, newY)) {
        pacmanX = newX;
        pacmanY = newY;

        if (direction !== "") {
            gameStarted = true;
        }
        pacman.style.transform = `translate(${pacmanX}px, ${pacmanY}px)`;
        ghost.style.transform = `translate(${ghostX}px, ${ghostY}px)`;

        const row = Math.floor(pacmanY / CELL_SIZE);
        const col = Math.floor(pacmanX / CELL_SIZE);

        const cell = maze.children[row * COLS + col];

        if (cell.classList.contains("pellet")) {
            cell.classList.remove("pellet");

            score += 10;
            scoreDisplay.textContent = score;
        }
    }


    requestAnimationFrame(gameLoop);
}

requestAnimationFrame(gameLoop);

// ========================================
// Wall Collision Detection
// ========================================
function canMove(x, y) {
    const bounds = getPacmanBounds(x, y);

    const leftCol = Math.floor(bounds.left / CELL_SIZE);
    const rightCol = Math.floor((bounds.right - 1) / CELL_SIZE);

    const topRow = Math.floor(bounds.top / CELL_SIZE);
    const bottomRow = Math.floor((bounds.bottom - 1) / CELL_SIZE);

    if (
        topRow < 0 ||
        bottomRow >= ROWS ||
        leftCol < 0 ||
        rightCol >= COLS
    ) {
        return false;
    }

    if (
        mazeLayout[topRow][leftCol] === "#" ||
        mazeLayout[topRow][rightCol] === "#" ||
        mazeLayout[bottomRow][leftCol] === "#" ||
        mazeLayout[bottomRow][rightCol] === "#"
    ) {
        return false;
    }

    return true;
}
// Calculate Pac-Man's boundaries for collision detection.
function getPacmanBounds(x, y) {
    return {
        left: x,
        right: x + 16,
        top: y,
        bottom: y + 16
    };
}
// ========================================
// Lives and Game Over
// ========================================
function loseLife() {
    lives--;
    livesDisplay.textContent = lives;

    if (lives <= 0) {
        lives = 0;
        livesDisplay.textContent = lives;
        isPaused = true;

        pauseTitle.textContent = "GAME OVER";
        continueBtn.style.display = "none";
        pauseScreen.style.display = "flex";
        return;
    }

    // Reset positions
    pacmanX = 18;
    pacmanY = 18;

    ghostX = 240;
    ghostY = 250;

    // Stop Pac-Man's movement
    direction = null;

    // Reset ghost path
    ghostPath = [];
    ghostPathIndex = 0;
}

// ========================================
// Ghost Movement
// ========================================
function moveGhost(deltaTime) {
    if (!gameStarted) return;

    // Find the ghost's current cell.
    const ghostRow = Math.floor(ghostY / CELL_SIZE);
    const ghostCol = Math.floor(ghostX / CELL_SIZE);

    // Find Pac-Man's current cell.
    const pacmanRow = Math.floor(pacmanY / CELL_SIZE);
    const pacmanCol = Math.floor(pacmanX / CELL_SIZE);

    // Find a new path when needed.
    if (
        ghostPath.length === 0 ||
        ghostPathIndex >= ghostPath.length ||
        ghostPath[ghostPath.length - 1][0] !== pacmanRow ||
        ghostPath[ghostPath.length - 1][1] !== pacmanCol
    ) {
        ghostPath = findPath(
            ghostRow,
            ghostCol,
            pacmanRow,
            pacmanCol
        );

        ghostPathIndex = 1;
    }

    if (ghostPath.length === 0 || ghostPathIndex >= ghostPath.length) {
        return;
    }

    // Convert the next cell into pixel coordinates.
    const [row, col] = ghostPath[ghostPathIndex];

    const targetX = col * CELL_SIZE + 1;
    const targetY = row * CELL_SIZE + 1;

    // Calculate the direction toward the target.
    const dx = targetX - ghostX;
    const dy = targetY - ghostY;

    const distance = Math.sqrt(dx * dx + dy * dy);
    const ghostSpeed = 60;
    const moveDistance = ghostSpeed * deltaTime;

    if (distance <= moveDistance) {
        ghostX = targetX;
        ghostY = targetY;
        ghostPathIndex++;
    } else {
        ghostX += (dx / distance) * moveDistance;
        ghostY += (dy / distance) * moveDistance;
    }

    ghost.style.transform = `translate(${ghostX}px, ${ghostY}px)`;
}

// Check whether Pac-Man and the ghost overlap.
function checkGhostCollision() {
    const pacmanBounds = getPacmanBounds(pacmanX, pacmanY);
    const ghostBounds = getPacmanBounds(ghostX, ghostY);

    if (
        pacmanBounds.left < ghostBounds.right &&
        pacmanBounds.right > ghostBounds.left &&
        pacmanBounds.top < ghostBounds.bottom &&
        pacmanBounds.bottom > ghostBounds.top
    ) {
        loseLife();

        pacman.style.transform = `translate(${pacmanX}px, ${pacmanY}px)`;
        ghost.style.transform = `translate(${ghostX}px, ${ghostY}px)`;
    }
}
// ========================================
// Ghost Pathfinding (BFS)
// ========================================
function findPath(startRow, startCol, targetRow, targetCol) {
    const queue = [[startRow, startCol]];

    const visited = Array.from(
        { length: ROWS },
        () => Array(COLS).fill(false)
    );

    const previous = Array.from(
        { length: ROWS },
        () => Array(COLS).fill(null)
    );

    visited[startRow][startCol] = true;

    const directions = [
        [-1, 0], // Up
        [1, 0],  // Down
        [0, -1], // Left
        [0, 1]   // Right
    ];

    while (queue.length > 0) {
        const [row, col] = queue.shift();

        if (row === targetRow && col === targetCol) {
            break;
        }

        for (const [dr, dc] of directions) {
            const nextRow = row + dr;
            const nextCol = col + dc;

            if (
                nextRow < 0 ||
                nextRow >= ROWS ||
                nextCol < 0 ||
                nextCol >= COLS ||
                mazeLayout[nextRow][nextCol] === "#" ||
                visited[nextRow][nextCol]
            ) {
                continue;
            }

            visited[nextRow][nextCol] = true;
            previous[nextRow][nextCol] = [row, col];

            queue.push([nextRow, nextCol]);
        }
    }

    if (!visited[targetRow][targetCol]) {
        return [];
    }

    const path = [];
    let current = [targetRow, targetCol];

    while (current !== null) {
        path.unshift(current);

        const [row, col] = current;
        current = previous[row][col];
    }

    return path;
}
