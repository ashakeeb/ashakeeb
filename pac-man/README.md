# Pac-Man

A single-player Pac-Man game built with HTML, CSS, and vanilla JavaScript.

The game uses the DOM for rendering and `requestAnimationFrame()` for smooth movement and animation. No frameworks or Canvas are used.

## Features

- Classic Pac-Man-style maze.
- Smooth keyboard-controlled movement.
- Wall collision detection.
- Pellet collection and score tracking.
- Ghost enemy that follows Pac-Man using a pathfinding algorithm (BFS).
- Three lives.
- Game timer.
- Pause menu with Continue and Restart options.
- Game Over screen.
- Restart resets the game, including the maze, score, lives, timer, and character positions.
- Side tunnel that allows Pac-Man to travel from one side of the maze to the other.

## Controls

| Key | Action |
|---|---|
| Arrow Up | Move up |
| Arrow Down | Move down |
| Arrow Left | Move left |
| Arrow Right | Move right |
| Pause button | Pause or resume the game |

Hold an arrow key to keep moving. Release it to stop.

## Technologies

- HTML5
- CSS3
- JavaScript (Vanilla)

## How to Run

1. Clone or download the project.
2. Open the project folder.
3. Open `index.html` in a web browser.
4. Start playing!

## Performance

The game uses `requestAnimationFrame()` to update movement and animation. Performance was measured using the browser's Developer Tools Performance panel to check frame timing and dropped frames.

## Project Structure

```text
pac-man/
├── index.html
├── style.css
├── script.js
├── README.md
