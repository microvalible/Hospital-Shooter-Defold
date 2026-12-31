function play_sound(sound)
	msg.post('proxy:/sound#sound', 'play_' .. sound)
end

-- every sound message should be 'play_[soundname]'
