function hide(button)
	msg.post('.', 'release_input_focus')
	gui.set_enabled(button, false)
	gui.set_visible(button, false)
end

function show(button)
	msg.post('.', 'acquire_input_focus')
	gui.set_enabled(button, true)
	gui.set_visible(button, true)

	gui.set_visible(gui.get_node('rootnode'), false)
end

function show_template(button)
	msg.post('.', 'acquire_input_focus')
	gui.set_enabled(button, true)
	gui.set_visible(button, true)

	gui.set_visible(gui.get_node('popupTemplate/rootnode'), false)
end



-- Put functions in this file to use them in several other scripts.
-- To get access to the functions, you need to put:
-- require "my_directory.my_file"
-- in any script using the functions.
