local tile_size = 32
local filled_tiles = {}

local function is_tile_empty(x, y)
	return not (filled_tiles[x] and filled_tiles[x][y])
end

local function mark_tile_filled(x, y)
	if not filled_tiles[x] then
		filled_tiles[x] = {}
	end
	filled_tiles[x][y] = true
end

local function coords_to_screen(x, y)
	return vmath.vector3((x - 1) * tile_size + tile_size / 2, (y - 1) * tile_size + tile_size / 2, 0)
end

local function setup_astar(map_width, map_height, tilemap_path, layer)
	
	print(map_width, map_height, tilemap_path, layer)
	
	local map = {}
	local tiles = tilemap.get_tiles(tilemap_path, layer)
	for y = 1, map_height do
		for x = 1, map_width do
			local tile = tiles[x][y]
			if (tile == 51) and is_tile_empty(x, y) then
				table.insert(map, 1)  -- Walkable
			else
				table.insert(map, 0)  -- Non-walkable
			end
		end
	end


	
	-- A* configuration
	local direction = astar.DIRECTION_EIGHT
	local allocate = map_width * map_height
	local typical_adjacent = 8
	local cache = true
	local use_zero = false
	local flip_map = false
	map.map_id = astar.new_map_id()
	astar.setup(map_width, map_height, direction, allocate, typical_adjacent, cache, use_zero, flip_map, map.map_id)
	astar.set_map(map, map.map_id)

	local costs = {
		[1] = {
			1.0,  -- E
			1.0,  -- N
			1.0,  -- W
			1.0,  -- S
			1.41, -- NE
			1.41, -- NW
			1.41, -- SW
			1.41  -- SE
		},
	}
	astar.set_costs(costs, map.map_id)
end

local function find_path(start_x, start_y, end_x, end_y)
	
	print('FINDING PATH')

	local status, size, total_cost, path = astar.solve(start_x, start_y, end_x, end_y)

	if status == astar.SOLVED then
		local waypoints = {}
		for _, tile in ipairs(path) do
			table.insert(waypoints, {x = tile.x, y = tile.y})
		end
		return waypoints, total_cost
	elseif status == astar.NO_SOLUTION then
		print("NO_SOLUTION")
		
		-- what coordinate the zombie stops 
		print(start_x, start_y)
	elseif status == astar.START_END_SAME then
		print("START_END_SAME")
	end
	return nil, 0
end

return {
	find_path = find_path,
	setup_astar = setup_astar
}