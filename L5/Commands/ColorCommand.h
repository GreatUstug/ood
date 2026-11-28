#ifndef L4_COLORCOMMAND_H
#define L4_COLORCOMMAND_H
#include "ICommand.h"
#include "Model/Picture.h"
#include "Model/GroupFigure.h"

class ColorCommand : public ICommand
{
public:
	ColorCommand(shapes::Picture& picture, std::vector<std::string> ids, const Color& newColor, shapes::ColorTarget target)
		: m_picture(picture), m_ids(std::move(ids)), m_newColor(newColor), m_target(target)
	{
		for (const auto& id : m_ids)
		{
			shapes::Figure* fig = m_picture.GetShapeDeep(id);
			if (!fig) continue;

			CollectOldColors(fig, id);
		}
	}

	~ColorCommand() override = default;

	void Execute() override
	{
		m_picture.ColorShapes(m_ids, m_newColor, m_target);
	}

	void Unexecute() override
	{
		std::size_t colorIdx = 0;
		for (const auto& id : m_ids)
		{
			shapes::Figure* fig = m_picture.GetShapeDeep(id);
			if (!fig) continue;

			RestoreColor(fig, id, colorIdx);
		}
	}

	std::vector<std::string> AffectedIds() const override
	{
		return m_ids;
	}

private:
	void CollectOldColors(const shapes::Figure* fig, const std::string& id)
	{
		if (fig->GetType() == "group")
		{
			// Сначала сама группа
			m_oldIds.push_back(id);
			m_oldColors.push_back(m_target == shapes::ColorTarget::Fill
				? fig->GetFillColor() : fig->GetStrokeColor());

			// Потом все дети (рекурсивно)
			for (const auto& child : fig->GetChildren())
			{
				CollectOldColors(child.get(), child->GetId());
			}
		}
		else
		{
			m_oldIds.push_back(id);
			m_oldColors.push_back(m_target == shapes::ColorTarget::Fill
				? fig->GetFillColor() : fig->GetStrokeColor());
		}
	}

	void RestoreColor(shapes::Figure* fig, const std::string& id, std::size_t& colorIdx)
	{
		if (fig->GetType() == "group")
		{
			if (colorIdx < m_oldColors.size())
			{
				if (m_target == shapes::ColorTarget::Fill)
					fig->SetFillColor(m_oldColors[colorIdx]);
				else
					fig->SetStrokeColor(m_oldColors[colorIdx]);
				colorIdx++;
			}

			for (const auto& child : fig->GetChildren())
			{
				RestoreColor(child.get(), child->GetId(), colorIdx);
			}
		}
		else
		{
			if (colorIdx < m_oldColors.size())
			{
				if (m_target == shapes::ColorTarget::Fill)
					fig->SetFillColor(m_oldColors[colorIdx]);
				else
					fig->SetStrokeColor(m_oldColors[colorIdx]);
				colorIdx++;
			}
		}
	}

	shapes::Picture& m_picture;
	std::vector<std::string> m_ids;
	Color m_newColor;
	std::vector<std::string> m_oldIds;
	std::vector<Color> m_oldColors;
	shapes::ColorTarget m_target;
};
#endif //L4_COLORCOMMAND_H